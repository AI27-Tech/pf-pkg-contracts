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

// Code generated by protoc-gen-go. DO NOT EDIT.
// versions:
// 	protoc-gen-go v1.34.2
// 	protoc        (unknown)
// source: ai27/eventos/v1/sin_senal.proto

package eventosv1

import (
	protoreflect "google.golang.org/protobuf/reflect/protoreflect"
	protoimpl "google.golang.org/protobuf/runtime/protoimpl"
	timestamppb "google.golang.org/protobuf/types/known/timestamppb"
	reflect "reflect"
	sync "sync"
)

const (
	// Verify that this generated code is sufficiently up-to-date.
	_ = protoimpl.EnforceVersion(20 - protoimpl.MinVersion)
	// Verify that runtime/protoimpl is sufficiently up-to-date.
	_ = protoimpl.EnforceVersion(protoimpl.MaxVersion - 20)
)

// sin_senal.detectado — el viaje pasó de ninguna unidad sin señal a alguna.
type SinSenalDetectado struct {
	state         protoimpl.MessageState
	sizeCache     protoimpl.SizeCache
	unknownFields protoimpl.UnknownFields

	// Viaje afectado. Es el `Sobre.agregado_id`.
	ViajeId string `protobuf:"bytes,1,opt,name=viaje_id,json=viajeId,proto3" json:"viaje_id,omitempty"`
	// Unidades del viaje sin señal en `detectado_en`. Foto de ese instante: si
	// otra unidad la pierde después, no se publica un evento nuevo. Nunca vacío.
	UnidadesIds []string `protobuf:"bytes,2,rep,name=unidades_ids,json=unidadesIds,proto3" json:"unidades_ids,omitempty"`
	// Instante en que se cumplió la pérdida. Es el MÁXIMO de tres instantes:
	//
	//	a) el `located_at` de la última muestra de la primera unidad en vencer más
	//	   el plazo que le tocaba (tiempo de alerta o umbral de frescura), con el
	//	   plazo vigente al evaluar;
	//	b) el último `recuperado_en` publicado para ese viaje, más 1 µs;
	//	c) el instante en que esa unidad entró al viaje (su `asignada_en` en la
	//	   proyección de `tracking`).
	//
	// Los pisos b) y c) hacen que `detectado_en` sea siempre POSTERIOR al mayor
	// `cerrada_en` del viaje, y así la regla 1 de `operacion` no descarta en
	// silencio una alerta legítima. Sin el piso fallan dos secuencias: (1) el
	// viaje abre D(t1) y cierra R(t2); una reasignación mete una unidad con una
	// muestra vieja y `located_at + plazo` ≤ t2, el `detectado` se descarta,
	// `tracking` cree que ya lo publicó y no lo reintenta; (2) R(300) con muestra
	// de `located_at` 290 y el plazo de alerta baja de 60 s a 10 s: a las 305 s
	// `detectado_en` sería 290 + 10 = 300, que no es posterior a `cerrada_en` 300.
	// Se deriva de los datos y no del reloj de quien publica. Una vez publicado,
	// `tracking` lo persiste y NO lo recalcula, aunque el plazo cambie después. No
	// es `Sobre.ocurrido_en`.
	DetectadoEn *timestamppb.Timestamp `protobuf:"bytes,3,opt,name=detectado_en,json=detectadoEn,proto3" json:"detectado_en,omitempty"`
}

func (x *SinSenalDetectado) Reset() {
	*x = SinSenalDetectado{}
	if protoimpl.UnsafeEnabled {
		mi := &file_ai27_eventos_v1_sin_senal_proto_msgTypes[0]
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		ms.StoreMessageInfo(mi)
	}
}

func (x *SinSenalDetectado) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*SinSenalDetectado) ProtoMessage() {}

func (x *SinSenalDetectado) ProtoReflect() protoreflect.Message {
	mi := &file_ai27_eventos_v1_sin_senal_proto_msgTypes[0]
	if protoimpl.UnsafeEnabled && x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

// Deprecated: Use SinSenalDetectado.ProtoReflect.Descriptor instead.
func (*SinSenalDetectado) Descriptor() ([]byte, []int) {
	return file_ai27_eventos_v1_sin_senal_proto_rawDescGZIP(), []int{0}
}

func (x *SinSenalDetectado) GetViajeId() string {
	if x != nil {
		return x.ViajeId
	}
	return ""
}

func (x *SinSenalDetectado) GetUnidadesIds() []string {
	if x != nil {
		return x.UnidadesIds
	}
	return nil
}

func (x *SinSenalDetectado) GetDetectadoEn() *timestamppb.Timestamp {
	if x != nil {
		return x.DetectadoEn
	}
	return nil
}

// sin_senal.recuperado — el viaje pasó de alguna unidad sin señal a ninguna.
type SinSenalRecuperado struct {
	state         protoimpl.MessageState
	sizeCache     protoimpl.SizeCache
	unknownFields protoimpl.UnknownFields

	// Viaje afectado. Es el `Sobre.agregado_id`.
	ViajeId string `protobuf:"bytes,1,opt,name=viaje_id,json=viajeId,proto3" json:"viaje_id,omitempty"`
	// Unidades que seguían sin señal justo antes de recuperarse, es decir, las
	// últimas en volver a reportar. Nunca vacío.
	UnidadesIds []string `protobuf:"bytes,2,rep,name=unidades_ids,json=unidadesIds,proto3" json:"unidades_ids,omitempty"`
	// Instante con que `operacion` cierra la condición (`cerrada_en`). No es
	// `Sobre.ocurrido_en`. Siempre es el MÁXIMO entre un instante de causa y el
	// `detectado_en` del evento abierto (piso: nunca menor que `abierta_en`):
	//   - La última unidad sin señal VOLVIÓ a reportar: el instante de causa es el
	//     `located_at` de la muestra con que volvió. «La muestra con que volvió»
	//     es la de `located_at` MÁXIMO entre las recibidas desde la evaluación
	//     anterior, no la de llegada.
	//   - La última unidad sin señal DEJÓ el viaje (reasignación, cambio de enlace
	//     o de vehículo, unidad inactiva): el instante de causa es el del evento
	//     que lo causó: `reasignado_en` de `viaje.reasignado`, `cambiado_en` de
	//     `enlace_motive.cambiado` o `cambiada_en` de `unidad.cambiada`.
	//
	// NO se publica `recuperado` porque el viaje deje de estar en curso: eso lo
	// cierra `operacion` (ver CIERRE POR TÉRMINO DEL VIAJE).
	RecuperadoEn *timestamppb.Timestamp `protobuf:"bytes,3,opt,name=recuperado_en,json=recuperadoEn,proto3" json:"recuperado_en,omitempty"`
}

func (x *SinSenalRecuperado) Reset() {
	*x = SinSenalRecuperado{}
	if protoimpl.UnsafeEnabled {
		mi := &file_ai27_eventos_v1_sin_senal_proto_msgTypes[1]
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		ms.StoreMessageInfo(mi)
	}
}

func (x *SinSenalRecuperado) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*SinSenalRecuperado) ProtoMessage() {}

func (x *SinSenalRecuperado) ProtoReflect() protoreflect.Message {
	mi := &file_ai27_eventos_v1_sin_senal_proto_msgTypes[1]
	if protoimpl.UnsafeEnabled && x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

// Deprecated: Use SinSenalRecuperado.ProtoReflect.Descriptor instead.
func (*SinSenalRecuperado) Descriptor() ([]byte, []int) {
	return file_ai27_eventos_v1_sin_senal_proto_rawDescGZIP(), []int{1}
}

func (x *SinSenalRecuperado) GetViajeId() string {
	if x != nil {
		return x.ViajeId
	}
	return ""
}

func (x *SinSenalRecuperado) GetUnidadesIds() []string {
	if x != nil {
		return x.UnidadesIds
	}
	return nil
}

func (x *SinSenalRecuperado) GetRecuperadoEn() *timestamppb.Timestamp {
	if x != nil {
		return x.RecuperadoEn
	}
	return nil
}

var File_ai27_eventos_v1_sin_senal_proto protoreflect.FileDescriptor

var file_ai27_eventos_v1_sin_senal_proto_rawDesc = []byte{
	0x0a, 0x1f, 0x61, 0x69, 0x32, 0x37, 0x2f, 0x65, 0x76, 0x65, 0x6e, 0x74, 0x6f, 0x73, 0x2f, 0x76,
	0x31, 0x2f, 0x73, 0x69, 0x6e, 0x5f, 0x73, 0x65, 0x6e, 0x61, 0x6c, 0x2e, 0x70, 0x72, 0x6f, 0x74,
	0x6f, 0x12, 0x0f, 0x61, 0x69, 0x32, 0x37, 0x2e, 0x65, 0x76, 0x65, 0x6e, 0x74, 0x6f, 0x73, 0x2e,
	0x76, 0x31, 0x1a, 0x1f, 0x67, 0x6f, 0x6f, 0x67, 0x6c, 0x65, 0x2f, 0x70, 0x72, 0x6f, 0x74, 0x6f,
	0x62, 0x75, 0x66, 0x2f, 0x74, 0x69, 0x6d, 0x65, 0x73, 0x74, 0x61, 0x6d, 0x70, 0x2e, 0x70, 0x72,
	0x6f, 0x74, 0x6f, 0x22, 0x90, 0x01, 0x0a, 0x11, 0x53, 0x69, 0x6e, 0x53, 0x65, 0x6e, 0x61, 0x6c,
	0x44, 0x65, 0x74, 0x65, 0x63, 0x74, 0x61, 0x64, 0x6f, 0x12, 0x19, 0x0a, 0x08, 0x76, 0x69, 0x61,
	0x6a, 0x65, 0x5f, 0x69, 0x64, 0x18, 0x01, 0x20, 0x01, 0x28, 0x09, 0x52, 0x07, 0x76, 0x69, 0x61,
	0x6a, 0x65, 0x49, 0x64, 0x12, 0x21, 0x0a, 0x0c, 0x75, 0x6e, 0x69, 0x64, 0x61, 0x64, 0x65, 0x73,
	0x5f, 0x69, 0x64, 0x73, 0x18, 0x02, 0x20, 0x03, 0x28, 0x09, 0x52, 0x0b, 0x75, 0x6e, 0x69, 0x64,
	0x61, 0x64, 0x65, 0x73, 0x49, 0x64, 0x73, 0x12, 0x3d, 0x0a, 0x0c, 0x64, 0x65, 0x74, 0x65, 0x63,
	0x74, 0x61, 0x64, 0x6f, 0x5f, 0x65, 0x6e, 0x18, 0x03, 0x20, 0x01, 0x28, 0x0b, 0x32, 0x1a, 0x2e,
	0x67, 0x6f, 0x6f, 0x67, 0x6c, 0x65, 0x2e, 0x70, 0x72, 0x6f, 0x74, 0x6f, 0x62, 0x75, 0x66, 0x2e,
	0x54, 0x69, 0x6d, 0x65, 0x73, 0x74, 0x61, 0x6d, 0x70, 0x52, 0x0b, 0x64, 0x65, 0x74, 0x65, 0x63,
	0x74, 0x61, 0x64, 0x6f, 0x45, 0x6e, 0x22, 0x93, 0x01, 0x0a, 0x12, 0x53, 0x69, 0x6e, 0x53, 0x65,
	0x6e, 0x61, 0x6c, 0x52, 0x65, 0x63, 0x75, 0x70, 0x65, 0x72, 0x61, 0x64, 0x6f, 0x12, 0x19, 0x0a,
	0x08, 0x76, 0x69, 0x61, 0x6a, 0x65, 0x5f, 0x69, 0x64, 0x18, 0x01, 0x20, 0x01, 0x28, 0x09, 0x52,
	0x07, 0x76, 0x69, 0x61, 0x6a, 0x65, 0x49, 0x64, 0x12, 0x21, 0x0a, 0x0c, 0x75, 0x6e, 0x69, 0x64,
	0x61, 0x64, 0x65, 0x73, 0x5f, 0x69, 0x64, 0x73, 0x18, 0x02, 0x20, 0x03, 0x28, 0x09, 0x52, 0x0b,
	0x75, 0x6e, 0x69, 0x64, 0x61, 0x64, 0x65, 0x73, 0x49, 0x64, 0x73, 0x12, 0x3f, 0x0a, 0x0d, 0x72,
	0x65, 0x63, 0x75, 0x70, 0x65, 0x72, 0x61, 0x64, 0x6f, 0x5f, 0x65, 0x6e, 0x18, 0x03, 0x20, 0x01,
	0x28, 0x0b, 0x32, 0x1a, 0x2e, 0x67, 0x6f, 0x6f, 0x67, 0x6c, 0x65, 0x2e, 0x70, 0x72, 0x6f, 0x74,
	0x6f, 0x62, 0x75, 0x66, 0x2e, 0x54, 0x69, 0x6d, 0x65, 0x73, 0x74, 0x61, 0x6d, 0x70, 0x52, 0x0c,
	0x72, 0x65, 0x63, 0x75, 0x70, 0x65, 0x72, 0x61, 0x64, 0x6f, 0x45, 0x6e, 0x42, 0x60, 0x5a, 0x5e,
	0x67, 0x69, 0x74, 0x68, 0x75, 0x62, 0x2e, 0x63, 0x6f, 0x6d, 0x2f, 0x41, 0x49, 0x32, 0x37, 0x2d,
	0x54, 0x65, 0x63, 0x68, 0x2f, 0x70, 0x66, 0x2d, 0x70, 0x6b, 0x67, 0x2d, 0x63, 0x6f, 0x6e, 0x74,
	0x72, 0x61, 0x63, 0x74, 0x73, 0x2f, 0x70, 0x61, 0x63, 0x6b, 0x61, 0x67, 0x65, 0x73, 0x2f, 0x61,
	0x70, 0x69, 0x2d, 0x63, 0x6c, 0x69, 0x65, 0x6e, 0x74, 0x2d, 0x67, 0x6f, 0x2f, 0x65, 0x76, 0x65,
	0x6e, 0x74, 0x6f, 0x73, 0x2f, 0x61, 0x69, 0x32, 0x37, 0x2f, 0x65, 0x76, 0x65, 0x6e, 0x74, 0x6f,
	0x73, 0x2f, 0x76, 0x31, 0x3b, 0x65, 0x76, 0x65, 0x6e, 0x74, 0x6f, 0x73, 0x76, 0x31, 0x62, 0x06,
	0x70, 0x72, 0x6f, 0x74, 0x6f, 0x33,
}

var (
	file_ai27_eventos_v1_sin_senal_proto_rawDescOnce sync.Once
	file_ai27_eventos_v1_sin_senal_proto_rawDescData = file_ai27_eventos_v1_sin_senal_proto_rawDesc
)

func file_ai27_eventos_v1_sin_senal_proto_rawDescGZIP() []byte {
	file_ai27_eventos_v1_sin_senal_proto_rawDescOnce.Do(func() {
		file_ai27_eventos_v1_sin_senal_proto_rawDescData = protoimpl.X.CompressGZIP(file_ai27_eventos_v1_sin_senal_proto_rawDescData)
	})
	return file_ai27_eventos_v1_sin_senal_proto_rawDescData
}

var file_ai27_eventos_v1_sin_senal_proto_msgTypes = make([]protoimpl.MessageInfo, 2)
var file_ai27_eventos_v1_sin_senal_proto_goTypes = []any{
	(*SinSenalDetectado)(nil),     // 0: ai27.eventos.v1.SinSenalDetectado
	(*SinSenalRecuperado)(nil),    // 1: ai27.eventos.v1.SinSenalRecuperado
	(*timestamppb.Timestamp)(nil), // 2: google.protobuf.Timestamp
}
var file_ai27_eventos_v1_sin_senal_proto_depIdxs = []int32{
	2, // 0: ai27.eventos.v1.SinSenalDetectado.detectado_en:type_name -> google.protobuf.Timestamp
	2, // 1: ai27.eventos.v1.SinSenalRecuperado.recuperado_en:type_name -> google.protobuf.Timestamp
	2, // [2:2] is the sub-list for method output_type
	2, // [2:2] is the sub-list for method input_type
	2, // [2:2] is the sub-list for extension type_name
	2, // [2:2] is the sub-list for extension extendee
	0, // [0:2] is the sub-list for field type_name
}

func init() { file_ai27_eventos_v1_sin_senal_proto_init() }
func file_ai27_eventos_v1_sin_senal_proto_init() {
	if File_ai27_eventos_v1_sin_senal_proto != nil {
		return
	}
	if !protoimpl.UnsafeEnabled {
		file_ai27_eventos_v1_sin_senal_proto_msgTypes[0].Exporter = func(v any, i int) any {
			switch v := v.(*SinSenalDetectado); i {
			case 0:
				return &v.state
			case 1:
				return &v.sizeCache
			case 2:
				return &v.unknownFields
			default:
				return nil
			}
		}
		file_ai27_eventos_v1_sin_senal_proto_msgTypes[1].Exporter = func(v any, i int) any {
			switch v := v.(*SinSenalRecuperado); i {
			case 0:
				return &v.state
			case 1:
				return &v.sizeCache
			case 2:
				return &v.unknownFields
			default:
				return nil
			}
		}
	}
	type x struct{}
	out := protoimpl.TypeBuilder{
		File: protoimpl.DescBuilder{
			GoPackagePath: reflect.TypeOf(x{}).PkgPath(),
			RawDescriptor: file_ai27_eventos_v1_sin_senal_proto_rawDesc,
			NumEnums:      0,
			NumMessages:   2,
			NumExtensions: 0,
			NumServices:   0,
		},
		GoTypes:           file_ai27_eventos_v1_sin_senal_proto_goTypes,
		DependencyIndexes: file_ai27_eventos_v1_sin_senal_proto_depIdxs,
		MessageInfos:      file_ai27_eventos_v1_sin_senal_proto_msgTypes,
	}.Build()
	File_ai27_eventos_v1_sin_senal_proto = out.File
	file_ai27_eventos_v1_sin_senal_proto_rawDesc = nil
	file_ai27_eventos_v1_sin_senal_proto_goTypes = nil
	file_ai27_eventos_v1_sin_senal_proto_depIdxs = nil
}
