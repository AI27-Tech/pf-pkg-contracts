# Inventario contractual de eventos — tracer `v0.1.0-tracer.55`

> **La tabla de abajo es prosa; el dato legible por máquina es
> `contracts/events/registro.tipos.yaml`.** Desde `tracer.2` el registro es un
> archivo que las tools leen y sobre el que se generan los clientes Go y TS
> (`tools/gen-registro`), y `make check-registro` falla si esta tabla, el
> registro y los `.proto` dejan de decir lo mismo. Si cambias una fila de aquí,
> cámbiala también allá: el checker es el que mantiene la correspondencia.

Este inventario es parte del contrato (E0-T2). Declara, para cada familia de
evento **aprobada para el tracer**: productor → evento → consumidores durables →
agregado → clave derivable de orden → superficie de sensibilidad.

Reglas que este inventario materializa:

- El orden se preserva **por agregado**. El `MessageGroupId` de SNS/SQS FIFO se
  **deriva de la identidad canónica del agregado**; **no existe una clave
  global** y agregados distintos avanzan sin serializarse entre sí (ADR 29).
- Una familia con nombre o parámetros **no aprobados** no aparece aquí y no
  puede entrar al fanout. Un tipo/versión ausente del registro se rechaza antes
  del fanout y, si llega a un consumidor, se trata como evento venenoso.
- La superficie amplia lleva metadatos no sensibles. Desde `tracer.7` la
  superficie restringida incluye la conversación (E3); desde `tracer.17` también
  la emergencia (E7); desde `tracer.50`, la posición GPS normalizada (DEC-159).
  La bandeja (revisión de colección) sigue fuera.

## Familias del tracer

| Evento | Versión | Productor | Consumidores durables (V1) | Agregado (clave de orden) | Sensibilidad |
|---|---|---|---|---|---|
| `viaje.creado` | 1 | `operacion` | `mensajeria`, `reportes`, `procesamiento` | `viaje_id` | amplia |
| `viaje.estado_cambiado` | 1 | `operacion` | `mensajeria`, `reportes`, `procesamiento` | `viaje_id` | amplia |
| `viaje.asignado` | 1 | `operacion` | `mensajeria`, `reportes`, `procesamiento` | `viaje_id` | amplia |
| `viaje.reasignado` | 1 | `operacion` | `mensajeria`, `reportes`, `procesamiento` | `viaje_id` | amplia |
| `viaje.condicion_abierta` | 1 | `operacion` | `mensajeria`, `reportes` | `viaje_id` | amplia |
| `viaje.condicion_cerrada` | 1 | `operacion` | `mensajeria`, `reportes` | `viaje_id` | amplia |
| `viaje.mensajeria_habilitada` | 1 | `operacion` | `mensajeria` | `viaje_id` | amplia |
| `viaje.cliente_actualizado` | 1 | `operacion` | `mensajeria` | `viaje_id` | amplia |
| `viaje.cerrado` | 1 | `operacion` | `mensajeria`, `reportes` | `viaje_id` | amplia |
| `viaje.acceso_revocado` | 1 | `operacion` | `mensajeria`, `realtime` | `viaje_id` | amplia |
| `solicitud.creada` | 1 | `operacion` | `mensajeria` | `solicitud_id` | amplia |
| `solicitud.estado_cambiado` | 1 | `operacion` | `mensajeria` | `solicitud_id` | amplia |
| `sesion.revocada` | 1 | `identidad` | `bff`, `operacion`, `catalogos`, `reportes`, `mensajeria`, `realtime` | `sesion_id` | amplia |
| `catalogo.actualizado` | 1 | `catalogos` | `operacion`, `mensajeria` | `entidad` + `entidad_id` | amplia |
| `sujeto.creado` | 1 | `identidad` | `catalogos`, `mensajeria`, `reportes` | `sujeto_id` | amplia |
| `sujeto.desactivado` | 1 | `identidad` | `catalogos`, `mensajeria`, `reportes` | `sujeto_id` | amplia |
| `sujeto.reactivado` | 1 | `identidad` | `catalogos`, `mensajeria`, `reportes` | `sujeto_id` | amplia |
| `rol.asignado` | 1 | `identidad` | `mensajeria`, `reportes` | `sujeto_id` | amplia |
| `rol.revocado` | 1 | `identidad` | `mensajeria`, `reportes` | `sujeto_id` | amplia |
| `alcance.cambiado` | 1 | `identidad` | `operacion`, `reportes`, `mensajeria` | `sujeto_id` | amplia |
| `conversacion.abierta` | 1 | `mensajeria` | `realtime`, `reportes` | `conversacion_id` | restringida |
| `conversacion.enrutada` | 1 | `mensajeria` | `realtime`, `reportes` | `conversacion_id` | restringida |
| `conversacion.reclamada` | 1 | `mensajeria` | `realtime` | `conversacion_id` | restringida |
| `conversacion.liberada` | 1 | `mensajeria` | `realtime` | `conversacion_id` | restringida |
| `conversacion.transferida` | 1 | `mensajeria` | `realtime`, `reportes` | `conversacion_id` | restringida |
| `conversacion.atendida` | 1 | `mensajeria` | `realtime`, `reportes` | `conversacion_id` | restringida |
| `conversacion.cerrada` | 1 | `mensajeria` | `realtime`, `reportes` | `conversacion_id` | restringida |
| `mensaje.creado` | 1 | `mensajeria` | `realtime`, `reportes` | `conversacion_id` | restringida |
| `recibo.entregado` | 1 | `mensajeria` | `realtime` | `conversacion_id` | restringida |
| `recibo.leido` | 1 | `mensajeria` | `realtime` | `conversacion_id` | restringida |
| `membresia.cambiada` | 1 | `mensajeria` | `realtime` | `bandeja_id` | restringida |
| `emergencia.activada` | 1 | `mensajeria` | `realtime`, `reportes` | `caso_emergencia_id` | restringida |
| `emergencia.nota_agregada` | 1 | `mensajeria` | `realtime`, `reportes`, `operacion` | `caso_emergencia_id` | restringida |
| `emergencia.reclamada` | 1 | `mensajeria` | `realtime` | `caso_emergencia_id` | restringida |
| `emergencia.transferida` | 1 | `mensajeria` | `realtime`, `reportes` | `caso_emergencia_id` | restringida |
| `emergencia.resuelta` | 1 | `mensajeria` | `realtime`, `reportes` | `caso_emergencia_id` | restringida |
| `emergencia.cerrada` | 1 | `mensajeria` | `realtime`, `reportes` | `caso_emergencia_id` | restringida |
| `posicion.normalizada` | 1 | `procesamiento` | `procesamiento` | `unidad_id` si existe, si no `fuente` + `vehicle_id` | restringida |
| `enlace_motive.cambiado` | 1 | `catalogos` | `procesamiento` | `enlace_id` | amplia |
| `unidad.cambiada` | 1 | `operacion` | `procesamiento` | `unidad_id` | amplia |
| `sin_senal.detectado` | 1 | `procesamiento` | `operacion` | `viaje_id` | amplia |
| `sin_senal.recuperado` | 1 | `procesamiento` | `operacion` | `viaje_id` | amplia |
| `parametro.cambiado` | 1 | `catalogos` | `procesamiento` | `nombre` | amplia |

## Notas por familia

- **`viaje.*`** — Publicados por `operacion` desde el `outbox` de su módulo, en
  la misma transacción que el cambio (P17). El orden por `viaje_id` garantiza
  que `reportes` proyecta las transiciones de un mismo viaje en secuencia.
- **`sesion.revocada`** — Payload mínimo (`sesion_id`, `revocada_en`,
  `expira_en`). Se entrega por una **cola durable por servicio protegido**; el
  consumidor difunde internamente a todas sus réplicas antes de acusar (E0-T4).
  El corte total respeta los 30 segundos de ADR 26.
- **`catalogo.actualizado`** — Efecto idempotente (invalida caché). Reentregar
  sólo vuelve a invalidar. Desde `tracer.7` también lo consume `mensajeria`
  (caché de cliente para la lectura por lote).
  Desde `tracer.52` también lo emite el parámetro de umbral de frescura de la
  posición GPS (`entidad` `parametro`, `entidad_id` `frescura-posicion`, DEC-159
  #16.12); `entidad` es una cadena libre, así que el evento no cambia. `bff`, que
  lee el umbral, no es consumidor durable de este evento: si necesita
  invalidación por evento y no por vencimiento de caché, es un cambio de
  `registro.tipos.yaml` que queda fuera de esta ola.
- **`sujeto.creado`, `sujeto.desactivado`, `sujeto.reactivado`, `rol.asignado`,
  `rol.revocado`** (`sujeto.*`/`rol.*` desde `tracer.7`; `creado`/`reactivado`
  agregados después) — Publicados por `identidad` (gobierno E4-T6). `creado` y
  `reactivado` son hechos propios de ciclo de vida del sujeto; el alta publica
  `sujeto.creado` + `rol.asignado` en la misma transacción. Son la fuente de la
  proyección de pool de `mensajeria`. El alcance viaja en `alcance.cambiado`
  (ver abajo).
  Desde `tracer.46` los cuatro (`sujeto.desactivado`, `sujeto.reactivado`,
  `rol.asignado`, `rol.revocado`) llevan `idp_subject` (DEC-148 #59), para que
  `mensajeria` resuelva el `sub` del token.
- **`alcance.cambiado`** (`tracer.41`, DEC-149 #18 y #20; `idp_subject` en `tracer.42`, DEC-149 #22) — Alcance de
  monitoreo por cliente. `identidad`, dueño de "mis clientes" y de la
  jerarquía, lo publica con los clientes efectivos del sujeto para cada sujeto
  cuyo conjunto cambie: el Monitorista al fijar "mis clientes", y su Supervisor
  y su Coordinador al cambiar los clientes de un subordinado o la jerarquía; al
  retirarse el alcance por cambio de rol (DEC-140 #3), con el conjunto vacío.
  Lleva el conjunto completo (snapshot, idempotente). Lo proyectan
  `operacion`, `reportes` y `mensajeria`, que filtran por `viaje.cliente_id`
  sin cruce con unidades. La proyección se reconstruye con la lectura de
  snapshot con cursor `identidad.listarAlcances`, solo para servicio interno
  (ADR 26).
- **Conversación (`conversacion.*`, `mensaje.*`, `recibo.*`,
  `membresia.cambiada`)** (`tracer.7`) — Superficie **restringida**. Viajan por
  el tema restringido envueltos en `SobreVivo` (`sobre_vivo.proto`), que lleva
  `cursor_dominio`, `audience_version` y `target_sujeto_ids` (ADR 28 §4).
  `actor_real` no viaja: queda en la auditoría local de `mensajeria`.
- **Emergencia (`emergencia.*`)** (`tracer.17`) — Superficie **restringida**,
  mismo transporte que la conversación (`SobreVivo` por el tema restringido).
  Agregado = `caso_emergencia_id`. `emergencia.nota_agregada` suma `operacion`
  como consumidor durable: proyecta la nota al histórico interno del viaje
  (DEC-100 punto 1). `actor_real` no viaja; el cliente solo ve la vista mínima
  (ADR 21 §6).

- **Posición (`posicion.normalizada`)** (`tracer.50`, DEC-159) — Muestra
  normalizada de la señal GPS de Motive, publicada por `procesamiento` (el
  módulo `ingest` del mismo desplegable `tracking` normaliza y publica; no se
  declara otro productor). `procesamiento` es el único consumidor durable por
  ahora. Superficie **restringida e interna**: no se difunde a clientes ni
  activa `realtime`; la lectura del cliente viaja por `seguirViaje` (pull HTTP,
  DEC-159 #16). El transporte concreto se define con **ADR 2**; este contrato
  solo fija la sensibilidad. **No usa `SobreVivo`**: ese sobre es para entrega
  de realtime con destinatarios (ADR 28), no para este hecho interno.
  Agregado = `unidad_id` cuando existe; si no, `fuente` + `vehicle_id`
  (DEC-159 #10). `Sobre.agregado_id` (MessageGroupId) se llena con `unidad_id`
  cuando existe y, si no, con `motive:<vehicle_id>`: nunca queda vacío, ni
  siquiera para posiciones no atribuidas.
  Conserva `located_at` y `received_at` por separado, procedencia (`fuente`,
  `objeto`, `vehicle_id`), referencias opcionales de atribución (`gps_id`,
  `unidad_id`, `viaje_id`, `cliente_id`) y la `dedup_key`. El payload crudo
  **no viaja por el bus**: se conserva completo en el almacenamiento de
  `procesamiento`. `rumbo` y `velocidad` son `optional double` (proto3): la
  ausencia significa que el proveedor no los entregó y `0` es un valor real
  (norte / unidad detenida). Los duplicados y atrasos se conservan para
  diagnóstico; no son errores de negocio (DEC-159 #4).
- **Enlace de vehículos de Motive (`enlace_motive.cambiado`) y unidad
  (`unidad.cambiada`)** (`tracer.53`, E2-T12, DEC-163 #16) — Opción A: eventos
  con datos para que `procesamiento` arme su copia sin aristas hacia `catalogos`
  ni `operacion` (DEC-159 #16.13). `catalogos` publica `enlace_motive.cambiado`
  por cada vigencia que se abre o se cierra (crear, cambiar, quitar, baja del
  vehículo); `operacion` publica `unidad.cambiada` al crear o cambiar el
  vehículo o el `activa` de una unidad. `procesamiento` es consumidor durable de
  ambos. Superficie **amplia**: llevan identificadores y vigencias de
  configuración, no posición. `catalogo.actualizado` no cambia.
  - **Enlace:** vigencia = intervalo semiabierto `[vigente_desde, vigente_hasta)`.
    Un PUT publica dos eventos (cierre del `enlace_id` viejo y apertura de uno
    nuevo). El consumidor resuelve en el instante t por intervalos, no por orden
    de llegada; si dos se traslapan por llegada desordenada, gana el de
    `vigente_desde` más reciente. En un PUT, el `vigente_hasta` del enlace
    cerrado es IGUAL al `vigente_desde` del nuevo. `causa` de toda fila: `alta`,
    `cambio`, `quitado`, `baja_vehiculo`, `republicacion`. Una muestra anterior
    al primer enlace del vehículo queda sin enlace.
  - **Unidad:** `procesamiento` conserva la SECUENCIA de estados por unidad. La
    unidad vigente de un vehículo en t es la unidad cuyo estado más reciente con
    `cambiada_en` <= t tiene ese `vehiculo_id` y `activa`; con dos candidatas
    gana la de `cambiada_en` más reciente y, si empatan, la de `unidad_id`
    mayor (lexicográfico). `operacion` garantiza `cambiada_en` estrictamente
    creciente por `unidad_id`. Una muestra anterior al primer estado conocido
    queda sin unidad. No hay `vehiculo_id_anterior`.
  - **Estado inicial:** al arrancar, `catalogos` y `operacion` republican el
    estado vigente CON EL MISMO evento y conservando el `cambiado_en` /
    `cambiada_en` ORIGINAL (nunca now()). El consumidor es idempotente por
    (agregado, `cambiado_en` / `cambiada_en`). Solo se republica el estado
    vigente, no las vigencias cerradas previas al despliegue. Origen de
    `cambiada_en` en la unidad: el último cambio de `vehiculo_id` o `activa` si
    `operacion` lo conoce; si no, el instante de la republicación inicial
    (única excepción a "nunca now()"), y las muestras anteriores quedan sin
    unidad. Un cambio solo de custodios o cliente no mueve `cambiada_en`.
  - **Alcance de «muestra anterior queda sin unidad»** (`tracer.54`, DEC-165
    #4): aplica a la SERIE de posiciones y a la traza del viaje. La posición
    ACTUAL de una unidad usa la última muestra de su vehículo enlazado aunque
    sea anterior al enlace; una unidad no muestra la posición de un vehículo
    que ya no es suyo. Solo aclara el texto: los eventos no cambian.
- **Alerta de pérdida de señal (`sin_senal.detectado`, `sin_senal.recuperado`) y
  parámetros (`parametro.cambiado`)** (`tracer.55`, E2-T14, DEC-166). Salen del
  tema reservado `[sin_senal, telemetria, push]`; quedan reservados
  `telemetria` y `push`.
  - **Nivel viaje.** `procesamiento` (desplegable `tracking`) agrega por viaje
    (DEC-166 #13): `sin_senal.detectado` al pasar de ninguna unidad sin señal a
    alguna, `sin_senal.recuperado` al pasar de alguna a ninguna. El payload es
    mínimo: `viaje_id`, `unidades_ids` (las unidades afectadas en ese instante)
    y el instante (`detectado_en` / `recuperado_en`). `operacion` es el
    consumidor durable y abre y cierra la condición `SIN_SENAL`.
  - **Regla de detección.** Por cada unidad de un viaje EN CURSO y según su
    última muestra, con la regla `en_marcha` de DEC-165 #2: **en marcha**
    (estado `moving` O velocidad > 0, así que `moving` con 0 km/h cuenta) cuenta
    como sin señal cuando la antigüedad es MAYOR que el tiempo de alerta
    (`alerta_sin_senal`, 60 s); **detenido** (estado `on` y 0 km/h) rige el
    umbral de frescura (`frescura_posicion`, 300 s); **estacionado** (`off` y
    0 km/h) NUNCA cuenta; una muestra «omitida» no genera alerta. La velocidad
    «0» es exactamente 0 (tolerancia 0; `null` no es 0) y es la misma regla para
    `bff` (`movimiento`) y `procesamiento` (detección). Sin histéresis ni
    duración mínima: DEC-166 #9 acepta unas 0,5 alertas por hora de manejo, que
    se cierran solas.
  - **Estado de `tracking`.** Persiste por viaje el último `sin_senal.*`
    publicado, en la MISMA transacción que escribe el evento en el outbox (si
    cae entre persistir y publicar no se pierde el `detectado`), y no recalcula
    el instante de uno ya publicado (una reentrega republica el mismo
    contenido). También persiste los valores de `parametro.cambiado`: un
    reinicio no regresa a 300 s y 60 s, y la reconciliación de arranque usa los
    persistidos (los iniciales solo aplican si nunca llegó ninguno). Al arrancar
    reconcilia el estado persistido con el real de los viajes en curso y publica
    la transición faltante; un viaje ya terminal no publica nada. Así
    `detectado_en` es determinista aunque el plazo haya cambiado.
  - **Piso de `detectado_en`.** `detectado_en` = max(`located_at` de la última
    muestra de la primera unidad en vencer + el plazo vigente, el último
    `recuperado_en` publicado del viaje + 1 µs, el instante en que la unidad
    entró al viaje). Es siempre posterior al mayor `cerrada_en`, y la regla 1 de
    `operacion` no descarta en silencio una alerta legítima. Secuencias que lo
    motivan: (a) D(t1), R(t2), y una reasignación mete una unidad con muestra
    vieja, de modo que `located_at + plazo` ≤ t2; (b) R(300) con muestra de
    `located_at` 290 y el tiempo de alerta baja de 60 s a 10 s: a los 305 s
    `detectado_en` sería 300, no posterior a `cerrada_en` 300. En ambas
    `tracking` creería haber publicado y `operacion` lo descartaría.
  - **`recuperado_en`.** Es el máximo entre el instante de causa y el
    `detectado_en` del evento abierto. Si la última unidad sin señal volvió a
    reportar: el `located_at` de la muestra con que volvió. Si dejó el viaje:
    `reasignado_en` de `viaje.reasignado`, `cambiado_en` de
    `enlace_motive.cambiado` o `cambiada_en` de `unidad.cambiada`. «La muestra
    con que volvió» es la de `located_at` máximo entre las recibidas desde la
    evaluación anterior.
  - **Término del viaje.** `operacion` cierra `SIN_SENAL` en la misma
    transacción en que el viaje pasa a un estado terminal (`CERRADO`,
    `CANCELADO_POR_CLIENTE`), con `cerrada_en` = max(ese instante, `abierta_en`).
    `procesamiento` NO publica `recuperado` por eso, y un `recuperado` de un
    viaje terminal es no-op. `operacion` ignora `detectado` si el viaje
    no está en curso (`EN_EMBARQUE`, `EN_TRANSITO`, `EN_DESTINO`,
    `EN_DESCARGA`).
  - **Reglas del consumidor (`operacion`).** (1) `detectado` solo si el viaje
    está en curso, no hay fila abierta y su `detectado_en` es posterior al mayor
    `cerrada_en` previo del viaje y tipo; si no, se descarta. (2) `recuperado`
    solo si hay fila abierta y su `recuperado_en` no es menor que `abierta_en`
    (cierra con `recuperado_en`); si no, se DESCARTA: sin fila abierta, viaje
    terminal, o `recuperado_en` menor que `abierta_en` (reentrega de un ciclo
    anterior). (3) Llave de idempotencia (`viaje_id`, tipo de evento, instante);
    las reglas 1 y 2 bastan, sin registro de llaves aparte. (4) Un `detectado`
    reentregado tras su `recuperado` se descarta por el `cerrada_en`.
    (5) Término del viaje: `cerrada_en` = max(instante, `abierta_en`).
    `condicion_ya_abierta` (409) se trata como aplicado.
  - **Consumidores.** Un consumidor nuevo de `sin_senal.*` (en particular
    `realtime`) exige una ola nueva. `viaje.condicion_abierta` y
    `viaje.condicion_cerrada` con `SIN_SENAL` llegarán por primera vez a
    `mensajeria` y `reportes`, que deben tolerarlo.
  - **Sensibilidad amplia.** Con el criterio de este inventario (identificadores
    y vigencias de configuración, no posición, ruta ni datos de personas): los
    eventos solo llevan identificadores e instantes. No llevan coordenadas,
    dirección ni datos del vehículo de Motive.
  - **`parametro.cambiado`.** `procesamiento` no lee `catalogos` (DEC-159
    #16.13) y necesita dos valores, así que `catalogos` los publica: `nombre`
    (`frescura_posicion` o `alerta_sin_senal`), `valor_segundos` y
    `cambiado_en`. Cada PUT de cualquiera de los dos lo publica por outbox (esto
    cambia el comportamiento, no la forma, de `fijarUmbralFrescura`); al
    arrancar, `catalogos` republica el valor vigente de ambos con su
    `cambiado_en` ORIGINAL (nunca now()). El consumidor es idempotente por
    (`nombre`, `cambiado_en`), gana el más reciente y, mientras no recibe
    ninguno, usa los valores iniciales (300 s y 60 s); persiste los recibidos y
    un reinicio no los pierde. Un parámetro nunca fijado no se republica. El
    `cambiado_en` con el +1 µs es el mismo `actualizado_en` que `catalogos`
    guarda, para que la republicación lleve el mismo instante. `catalogos` garantiza `cambiado_en` estrictamente creciente
    por `nombre` (si el reloj no supera al último, usa el último + 1 µs), sin
    empates; el PUT responde 400 con un valor > 2147483647 (int32).
  - **Despliegue.** `catalogos` no debe publicar `parametro.cambiado` antes de
    que el fanout acepte el tipo. Primero se despliega el consumidor
    (`procesamiento`); después se reinicia `catalogos` para que republique el
    valor vigente de ambos parámetros. Hasta entonces `procesamiento` usa 300 s
    y 60 s.

## Fuera del tracer (declarado, NO incluido)

La familia de **bandeja** (revisión de colección) pertenece a la superficie
restringida y sigue declarada fuera. La familia de **emergencia** (E7) entró en
`tracer.17` (ver tabla).
Los eventos de telemetría/tracking (`telemetria.*`, `push.*`) son **V2** y no forman parte de ningún tema, cola ni clave de orden de
V1 (ADR 20). La familia `posicion.*` entró en `tracer.50` (DEC-159) solo como
hecho interno de `procesamiento`; no activa `telemetria`, `push` ni `realtime`.
`sin_senal.*` entró en `tracer.55` (E2-T14, DEC-166), solo hacia `operacion`.
