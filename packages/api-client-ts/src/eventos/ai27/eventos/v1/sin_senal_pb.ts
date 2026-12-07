// Eventos `sin_senal.detectado` y `sin_senal.recuperado`, publicados por
// `procesamiento` (desplegable `tracking`) para la alerta de pérdida de señal
// (E2-T14, DEC-166 #10 y #13). Orden por agregado = viaje_id.
//
// Consumidor durable: `operacion`, que abre y cierra la condición `SIN_SENAL`
// del viaje (`contracts/estados/viaje.estados.yaml` §C.2). Superficie AMPLIA,
// igual que `viaje.*`, `enlace_motive.cambiado` y `unidad.cambiada`: el
// registro reserva la superficie restringida a lo que revela posición, ruta o
// datos de personas, y estos eventos solo llevan identificadores e instantes.
// NO llevan coordenadas, dirección, velocidad ni datos del vehículo de Motive.
//
// NIVEL VIAJE, NO UNIDAD. `tracking` agrega por viaje (DEC-166 #13): una sola
// condición `SIN_SENAL` por viaje. Publica `sin_senal.detectado` cuando el viaje
// pasa de NINGUNA unidad sin señal a ALGUNA, y `sin_senal.recuperado` cuando
// pasa de ALGUNA a NINGUNA. Una segunda unidad que pierde la señal con la
// condición ya abierta, o una que se recupera mientras otra sigue sin señal, NO
// publican nada.
//
// REGLA DE DETECCIÓN. Se evalúa por cada unidad de un viaje EN CURSO (estados
// EN_EMBARQUE, EN_TRANSITO, EN_DESTINO y EN_DESCARGA; el mismo criterio con que
// `procesamiento` responde `listarPosicionesViaje`). Se clasifica la ÚLTIMA
// muestra de la unidad con las reglas 1, 4, 5 y 6 de `MovimientoEscolta`
// (bff.yaml), sin mirar su antigüedad. Esa clasificación es EXACTAMENTE la de
// DEC-165 #2, no una variante:
//   - `en_marcha`: estado `moving` O velocidad mayor que 0. Por tanto `moving`
//     con 0 km/h cuenta como en marcha, y también `off` con velocidad mayor que
//     0. La unidad cuenta como sin señal cuando la antigüedad de la muestra es
//     MAYOR que el TIEMPO DE ALERTA (parámetro `alerta_sin_senal`, 60 s al
//     inicio), contada desde su `located_at` sin muestra nueva.
//   - `detenido`: estado `on` (o ausente o desconocido) con velocidad 0. Rige el
//     UMBRAL DE FRESCURA (`frescura_posicion`, 300 s al inicio) en lugar del
//     tiempo de alerta, porque en ese estado el gateway reporta menos seguido
//     (DEC-166 #12).
//   - `estacionado`: estado `off` y velocidad 0. NUNCA cuenta como sin señal, con
//     cualquier antigüedad (DEC-165 #1, DEC-166 #7).
//   - una muestra que la tabla deja «omitida» (velocidad `null` sin estado
//     `moving`) NO genera alerta; qué hacer con ella sigue pendiente (DEC-165).
// BORDE ESTRICTO: la unidad cuenta como sin señal cuando la antigüedad es MAYOR
// que el plazo (`>`), no igual. Es el complemento del borde `≤` de `frescura`.
// VELOCIDAD «0» es EXACTAMENTE 0, con tolerancia 0; `null` NO es 0. La misma
// regla rige para `bff` (campo `movimiento`) y para `procesamiento` (esta
// detección): la velocidad «0» se evalúa igual en los dos. El panel y la alerta
// SÍ divergen, por diseño, en dos casos: una muestra «omitida» (el panel la
// marca `sin_senal` pasado el umbral de frescura; la alerta nunca la cuenta) y
// la ventana entre el tiempo de alerta (60 s) y el umbral de frescura (300 s),
// en que una unidad `en_marcha` ya genera alerta y el panel todavía no la marca.
// Una unidad sin ninguna muestra no cuenta. La unidad vuelve a contar como con
// señal en cuanto llega una muestra nueva (`located_at` posterior) que ya no
// cumple lo anterior. Los dos plazos los toma `procesamiento` de su copia de
// `parametro.cambiado`; no lee Catálogos (DEC-159 #16.13). El «ahora» de la
// detección es el reloj de `tracking`; un valor nuevo de un plazo aplica a las
// evaluaciones posteriores a su recepción y NO recalcula eventos ya publicados.
// SIN HISTÉRESIS NI DURACIÓN MÍNIMA: cada hueco que cumple la regla abre una
// condición y cada recuperación la cierra, aunque pasen segundos entre una y
// otra. DEC-166 #9 acepta unas 0,5 alertas por hora de manejo y se cierran
// solas; nadie agrega histéresis por su cuenta.
//
// ESTADO DE `tracking` (determinismo). `procesamiento` PERSISTE, por viaje, el
// último evento `sin_senal.*` que publicó (tipo, instante y `unidades_ids`) y NO
// recalcula el instante de un evento ya publicado: una reentrega o republicación
// emite el MISMO contenido (mismo tipo, mismo instante, mismas unidades). Eso
// hace determinista `detectado_en` aunque un plazo haya cambiado entre dos
// evaluaciones.
//   - ATOMICIDAD. Ese estado se persiste en la MISMA transacción que escribe el
//     evento en el outbox. Si el proceso cae entre persistir y publicar, no se
//     pierde el `detectado`: o están los dos o no está ninguno. Persistir antes
//     y publicar después, en transacciones distintas, no cumple el contrato.
//   - PARÁMETROS. Los valores recibidos de `parametro.cambiado` también se
//     persisten en `procesamiento` (ver `parametro.proto`). Un reinicio NO
//     regresa a 300 s y 60 s: la evaluación y la reconciliación de arranque usan
//     los valores persistidos. Los valores iniciales solo aplican a un `nombre`
//     del que nunca llegó ningún valor.
//   - RECONCILIACIÓN. Al arrancar compara el estado persistido con el estado
//     real de cada viaje EN CURSO y publica la transición faltante (por ejemplo
//     un `recuperado` que no alcanzó a salir porque `tracking` estaba caído), con
//     los instantes de las reglas de abajo. Un viaje que ya es TERMINAL al
//     reconciliar NO publica nada (lo cerró `operacion`, ver abajo) y su estado
//     persistido se descarta.
//
// CIERRE POR TÉRMINO DEL VIAJE. `operacion` cierra la condición `SIN_SENAL`
// abierta EN LA MISMA TRANSACCIÓN en que el viaje pasa a un estado terminal
// (`CERRADO` o `CANCELADO_POR_CLIENTE`, `viaje.estados.yaml`), con `cerrada_en`
// = MAX(instante de esa transición, `abierta_en` de la fila). El piso evita un
// `cerrada_en` anterior a `abierta_en` cuando el reloj de `operacion` y el dato
// de `tracking` están desfasados. `procesamiento` NO publica
// `sin_senal.recuperado` por término del viaje. `operacion` IGNORA un
// `sin_senal.detectado` cuando el viaje no está en curso.
//
// REGLAS DEL CONSUMIDOR (`operacion`). Son contrato: la idempotencia no depende
// solo del `evento_id` del sobre, porque `tracking` puede republicar con otro.
// Una sola lista, sin excepciones aparte:
//   1. `detectado` se aplica SOLO si el viaje está EN CURSO, NO hay fila abierta
//      de `SIN_SENAL` para el viaje Y su `detectado_en` es POSTERIOR al mayor
//      `cerrada_en` previo de ese viaje y tipo. En cualquier otro caso se
//      descarta. Con fila abierta es no-op (el 409 `condicion_ya_abierta` se
//      trata como aplicado, no como error).
//   2. `recuperado` se aplica SOLO si HAY fila abierta Y su `recuperado_en` NO es
//      menor que la `abierta_en` de esa fila; entonces la cierra con
//      `cerrada_en` = `recuperado_en`. En cualquier otro caso se DESCARTA, sin
//      cerrar nada: sin fila abierta (llegó antes que su `detectado`, o el viaje
//      es terminal y ya lo cerró `operacion`), o con `recuperado_en` MENOR que
//      `abierta_en` (un `recuperado` reentregado de un ciclo anterior no toca el
//      ciclo nuevo). Un `recuperado_en` IGUAL a `abierta_en` es legítimo (el
//      `max` de `tracking` lo produce) y cierra con duración cero.
//   3. La llave de idempotencia es (`viaje_id`, TIPO de evento, instante): el
//      tipo forma parte de la llave, así un `recuperado_en` igual al
//      `detectado_en` del ciclo siguiente no se confunde con un duplicado. Las
//      reglas 1 y 2 bastan por sí solas para reconocer un duplicado: `operacion`
//      no necesita guardar un registro de llaves vistas, las deduce de las filas.
//   4. Un `detectado` reentregado después de su `recuperado` se descarta por el
//      `cerrada_en` (regla 1). Un `recuperado` reentregado se descarta por la
//      regla 2. Así no nacen condiciones fantasma ni se cierra un ciclo nuevo.
//   5. Término del viaje: ver CIERRE POR TÉRMINO DEL VIAJE (misma transacción,
//      `cerrada_en` = MAX(instante, `abierta_en`)).
// Un consumidor nuevo de `sin_senal.*` (en particular `realtime`) exige una ola
// nueva del registro y revisión de sensibilidad. `viaje.condicion_abierta` y
// `viaje.condicion_cerrada` con `SIN_SENAL` llegarán por primera vez a
// `mensajeria` y `reportes`, que deben tolerarlo.

// @generated by protoc-gen-es v1.10.0 with parameter "target=ts"
// @generated from file ai27/eventos/v1/sin_senal.proto (package ai27.eventos.v1, syntax proto3)
/* eslint-disable */
// @ts-nocheck

import type { BinaryReadOptions, FieldList, JsonReadOptions, JsonValue, PartialMessage, PlainMessage } from "@bufbuild/protobuf";
import { Message, proto3, Timestamp } from "@bufbuild/protobuf";

/**
 * sin_senal.detectado — el viaje pasó de ninguna unidad sin señal a alguna.
 *
 * @generated from message ai27.eventos.v1.SinSenalDetectado
 */
export class SinSenalDetectado extends Message<SinSenalDetectado> {
  /**
   * Viaje afectado. Es el `Sobre.agregado_id`.
   *
   * @generated from field: string viaje_id = 1;
   */
  viajeId = "";

  /**
   * Unidades del viaje sin señal en `detectado_en`. Foto de ese instante: si
   * otra unidad la pierde después, no se publica un evento nuevo. Nunca vacío.
   *
   * @generated from field: repeated string unidades_ids = 2;
   */
  unidadesIds: string[] = [];

  /**
   * Instante en que se cumplió la pérdida. Es el MÁXIMO de tres instantes:
   *   a) el `located_at` de la última muestra de la primera unidad en vencer más
   *      el plazo que le tocaba (tiempo de alerta o umbral de frescura), con el
   *      plazo vigente al evaluar;
   *   b) el último `recuperado_en` publicado para ese viaje, más 1 µs;
   *   c) el instante en que esa unidad entró al viaje (su `asignada_en` en la
   *      proyección de `tracking`).
   * Los pisos b) y c) hacen que `detectado_en` sea siempre POSTERIOR al mayor
   * `cerrada_en` del viaje, y así la regla 1 de `operacion` no descarta en
   * silencio una alerta legítima. Sin el piso fallan dos secuencias: (1) el
   * viaje abre D(t1) y cierra R(t2); una reasignación mete una unidad con una
   * muestra vieja y `located_at + plazo` ≤ t2, el `detectado` se descarta,
   * `tracking` cree que ya lo publicó y no lo reintenta; (2) R(300) con muestra
   * de `located_at` 290 y el plazo de alerta baja de 60 s a 10 s: a las 305 s
   * `detectado_en` sería 290 + 10 = 300, que no es posterior a `cerrada_en` 300.
   * Se deriva de los datos y no del reloj de quien publica. Una vez publicado,
   * `tracking` lo persiste y NO lo recalcula, aunque el plazo cambie después. No
   * es `Sobre.ocurrido_en`.
   *
   * @generated from field: google.protobuf.Timestamp detectado_en = 3;
   */
  detectadoEn?: Timestamp;

  constructor(data?: PartialMessage<SinSenalDetectado>) {
    super();
    proto3.util.initPartial(data, this);
  }

  static readonly runtime: typeof proto3 = proto3;
  static readonly typeName = "ai27.eventos.v1.SinSenalDetectado";
  static readonly fields: FieldList = proto3.util.newFieldList(() => [
    { no: 1, name: "viaje_id", kind: "scalar", T: 9 /* ScalarType.STRING */ },
    { no: 2, name: "unidades_ids", kind: "scalar", T: 9 /* ScalarType.STRING */, repeated: true },
    { no: 3, name: "detectado_en", kind: "message", T: Timestamp },
  ]);

  static fromBinary(bytes: Uint8Array, options?: Partial<BinaryReadOptions>): SinSenalDetectado {
    return new SinSenalDetectado().fromBinary(bytes, options);
  }

  static fromJson(jsonValue: JsonValue, options?: Partial<JsonReadOptions>): SinSenalDetectado {
    return new SinSenalDetectado().fromJson(jsonValue, options);
  }

  static fromJsonString(jsonString: string, options?: Partial<JsonReadOptions>): SinSenalDetectado {
    return new SinSenalDetectado().fromJsonString(jsonString, options);
  }

  static equals(a: SinSenalDetectado | PlainMessage<SinSenalDetectado> | undefined, b: SinSenalDetectado | PlainMessage<SinSenalDetectado> | undefined): boolean {
    return proto3.util.equals(SinSenalDetectado, a, b);
  }
}

/**
 * sin_senal.recuperado — el viaje pasó de alguna unidad sin señal a ninguna.
 *
 * @generated from message ai27.eventos.v1.SinSenalRecuperado
 */
export class SinSenalRecuperado extends Message<SinSenalRecuperado> {
  /**
   * Viaje afectado. Es el `Sobre.agregado_id`.
   *
   * @generated from field: string viaje_id = 1;
   */
  viajeId = "";

  /**
   * Unidades que seguían sin señal justo antes de recuperarse, es decir, las
   * últimas en volver a reportar. Nunca vacío.
   *
   * @generated from field: repeated string unidades_ids = 2;
   */
  unidadesIds: string[] = [];

  /**
   * Instante con que `operacion` cierra la condición (`cerrada_en`). No es
   * `Sobre.ocurrido_en`. Siempre es el MÁXIMO entre un instante de causa y el
   * `detectado_en` del evento abierto (piso: nunca menor que `abierta_en`):
   *   - La última unidad sin señal VOLVIÓ a reportar: el instante de causa es el
   *     `located_at` de la muestra con que volvió. «La muestra con que volvió»
   *     es la de `located_at` MÁXIMO entre las recibidas desde la evaluación
   *     anterior, no la de llegada.
   *   - La última unidad sin señal DEJÓ el viaje (reasignación, cambio de enlace
   *     o de vehículo, unidad inactiva): el instante de causa es el del evento
   *     que lo causó: `reasignado_en` de `viaje.reasignado`, `cambiado_en` de
   *     `enlace_motive.cambiado` o `cambiada_en` de `unidad.cambiada`.
   * NO se publica `recuperado` porque el viaje deje de estar en curso: eso lo
   * cierra `operacion` (ver CIERRE POR TÉRMINO DEL VIAJE).
   *
   * @generated from field: google.protobuf.Timestamp recuperado_en = 3;
   */
  recuperadoEn?: Timestamp;

  constructor(data?: PartialMessage<SinSenalRecuperado>) {
    super();
    proto3.util.initPartial(data, this);
  }

  static readonly runtime: typeof proto3 = proto3;
  static readonly typeName = "ai27.eventos.v1.SinSenalRecuperado";
  static readonly fields: FieldList = proto3.util.newFieldList(() => [
    { no: 1, name: "viaje_id", kind: "scalar", T: 9 /* ScalarType.STRING */ },
    { no: 2, name: "unidades_ids", kind: "scalar", T: 9 /* ScalarType.STRING */, repeated: true },
    { no: 3, name: "recuperado_en", kind: "message", T: Timestamp },
  ]);

  static fromBinary(bytes: Uint8Array, options?: Partial<BinaryReadOptions>): SinSenalRecuperado {
    return new SinSenalRecuperado().fromBinary(bytes, options);
  }

  static fromJson(jsonValue: JsonValue, options?: Partial<JsonReadOptions>): SinSenalRecuperado {
    return new SinSenalRecuperado().fromJson(jsonValue, options);
  }

  static fromJsonString(jsonString: string, options?: Partial<JsonReadOptions>): SinSenalRecuperado {
    return new SinSenalRecuperado().fromJsonString(jsonString, options);
  }

  static equals(a: SinSenalRecuperado | PlainMessage<SinSenalRecuperado> | undefined, b: SinSenalRecuperado | PlainMessage<SinSenalRecuperado> | undefined): boolean {
    return proto3.util.equals(SinSenalRecuperado, a, b);
  }
}

