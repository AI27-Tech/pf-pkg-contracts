# Changelog — pf-pkg-contracts

Registro de cambios del repositorio. El formato y las reglas están definidos en
`.kiro/steering/changelog.md`. Entradas en español, las más recientes primero.

## 2026-12-23 12:00 [tracer.61] — Se retiran `ViajeSeguimiento.posicion`, `ViajeSeguimiento.posiciones` y los esquemas `PosicionCliente` y `PosicionEscoltaCliente` (DEC-172 #5)

**Para quién:** `pf-web-frontend-client`, `pf-web-frontend-internal`, `pf-svc-bff`, `pf-svc-core` (pin). Ninguno necesita cambios de código si no usaba esos campos.

**Resumen:** ola de limpieza. La posición de la escolta no sale al portal del cliente (DEC-172 #5). El `bff` dejó de llenar `posicion` y `posiciones` desde `bff v0.1.38` y el contrato los marcaba OBSOLETOS «para retirarse en una ola posterior». Esta es esa ola.

**Cambios:**
- `bff.yaml`: `ViajeSeguimiento` pierde `posicion` y `posiciones`. Afecta las respuestas de `seguirViaje` y `transicionarViajeCliente`.
- `bff.yaml`: se eliminan los esquemas `PosicionCliente` y `PosicionEscoltaCliente`. En los clientes generados desaparecen también `PosicionClienteFrescura`, `PosicionClienteObjeto` y las constantes `EnVivo` y `Stale` del paquete `bff`, que solo existían por esos esquemas (ningún otro enum del `bff` usa `en_vivo`/`stale`, así que no hay renombres de constantes de otros enums, §8).
- `bff.yaml`: los textos de `seguirViaje` y de `PosicionUnidad.direccion` ya no mencionan campos que no existen. Se conserva la regla: el cliente no recibe la posición de la escolta.
- No se tocan `PosicionesViaje`, `PosicionUnidad`, `listarPosicionesViaje`, `/api/v1/viajes/{id}/posiciones` ni lo de flota o estado vivo: son otros tipos, de audiencia interna.
- `VERSION` y `packages/api-client-ts/package.json` (y su lock) a `v0.1.0-tracer.61`. Regenerados Go y TS con `make generate`; el diff generado es solo el retiro.

**Verificación de no consumidores** (ramas `-d`): el portal del cliente (pin `tracer.59`), el panel interno (pin `tracer.57`) y el código Go del `bff` (pin `tracer.60`) no usan `PosicionCliente`, `PosicionEscoltaCliente`, `ViajeSeguimiento.posicion` ni `ViajeSeguimiento.posiciones`. Verificado por el Lead con búsqueda en esos repos.

**Compatibilidad:** incompatible a propósito: quitar un campo de una respuesta rompe a quien lo deserialice. `oasdiff` lo clasifica como advertencia (`response-optional-property-removed`, campos opcionales), no como ruptura, así que `breaking-openapi` pasa sin excepción y no se agrega `rompimientos/v0.1.0-tracer.61.yaml`. Es seguro porque el `bff` ya no los llenaba (llegaban ausentes, `null` o vacíos) y no hay consumidores.

## 2026-12-23 11:00 [tracer.60] — `ViajeResumen` gana `destinos`, `fecha_hora_servicio` y `tracto`; `ViajeSeguimiento` y `Viaje` ganan `tracto` (DEC-167 #6 y #9, DEC-187)

**Para quién:** `pf-svc-operacion` (llena `Viaje.tracto` en `listarViajes` y `obtenerViaje`), `pf-svc-bff` (llena los campos de `ViajeResumen` y `ViajeSeguimiento`), `pf-svc-core` (pin) y `pf-web-frontend-client` (el listado del cliente muestra destino, tracto y fecha del servicio; tarjeta de Gonzalo).

**Resumen:** ola aditiva. El listado (`ViajeResumen`) suma los destinos, la fecha y hora del servicio y el tracto del viaje; el detalle (`ViajeSeguimiento`) suma el tracto, que la ola `tracer.59` dejó «para después». `operacion` expone el tracto en `Viaje`.

**Cambios:**
- `operacion.yaml`: `Viaje.tracto` (`Tracto`, `nullable`, opcional). Es el tracto vigente del viaje: el que capturó el cliente en la solicitud (u Operación al crear) o, si la ficha técnica lo editó, el de la ficha, porque `guardarFicha` lo sobrescribe. La precedencia de DEC-167 #6 sale del dato guardado, no de una regla en el `bff`. Lo llenan `listarViajes` y `obtenerViaje`.
- `bff.yaml`: `ViajeResumen` suma `destinos` (lista de `DestinoCliente`, en el orden de las paradas), `fecha_hora_servicio` (misma forma y reglas que en `ViajeSeguimiento`) y `tracto` (`Tracto`, `nullable`). Los `required` no cambian. Aplican a ambas audiencias (Cliente e Interno).
- `bff.yaml`: `ViajeSeguimiento` suma `tracto` con la misma forma y regla. El `bff` lo pasa tal cual desde `operacion`.
- Textos desactualizados: `ViajeSeguimiento.destinos` ya no dice que `DestinoCliente` trae solo `nombre` y `numero_envio` (trae también `fecha_cita`); `DestinoCliente` dice que lo comparten `ViajeSeguimiento.destinos` y `ViajeResumen.destinos`.
- `VERSION` y `packages/api-client-ts/package.json` (y su lock) a `v0.1.0-tracer.60`. Regenerados Go y TS con `make generate`; el diff generado son solo los campos nuevos y sus comentarios, sin renombres de constantes de enum.

**Reglas del contrato:**
- Son datos del viaje, no la posición de la escolta (DEC-172 no cambia).
- `tracto: null` y ausente significan «sin tracto». Si la ficha técnica borra el tracto, el listado muestra `null` aunque el cliente lo hubiera capturado: el valor guardado manda.
- En Go `Tracto` y `FechaHoraServicio` son punteros sin `omitempty`, así que un `bff` que no los llena los serializa como `null`; el consumidor no debe sobrescribir un valor conocido con `null` en una respuesta que no es lectura completa.
- Fuera de esta ola: indicadores de emergencia e incidencias del listado (bloqueados), orden en servidor y el retiro de `posicion` y `posiciones`.

**Tarjeta:** https://trello.com/c/1QAt1sqi

**Condición de entrega:** ola que documenta comportamiento de `operacion` y del `bff`; no se promueve a `-m` antes de que los PR de `pf-svc-operacion` y `pf-svc-bff` que llenan los campos estén fusionados en `-d` (git-workflow §2.2). Nota: `crearViaje` de `operacion` hoy no guarda el `tracto` de `CrearViajeEntrada`; se corrige en el PR de `pf-svc-operacion`, no aquí.

**Compatibilidad:** aditiva. Orden de despliegue: contrato, `operacion`, `bff`, `core`, frontend.

## 2026-12-22 16:30 [tracer.59] — `ViajeSeguimiento` gana `origen`, `destinos` y `fecha_hora_servicio` (DEC-167 #9, DT-42)

**Para quién:** `pf-svc-bff` (llena los campos en `seguirViaje` y en `transicionarViajeCliente` desde lo que ya lee de `operacion`), `pf-svc-core` (pin) y `pf-web-frontend-client` (el detalle del viaje lee de `seguirViaje` y deja de recorrer `listarViajes`; tarjeta de Gonzalo).

**Resumen:** ola aditiva. La respuesta de `seguirViaje` (audiencia Cliente) incluye el origen, los destinos y la fecha y hora del servicio del propio viaje del cliente. Salda DT-42.

**Cambios:**
- `bff.yaml`: `ViajeSeguimiento` suma tres propiedades opcionales (los `required` no cambian). `origen`: `string`, igual que `ViajeResumen.origen`. `destinos`: lista de `DestinoCliente`, esquema nuevo y reducido (`nombre`, `numero_envio`, `fecha_cita`), en el orden de las paradas. Sin `arribo` (captura del operador de que la escolta llegó a la parada; DEC-172 #1 y #3 sacan del portal el «llegó a destino»). `fecha_cita` sí la ve el cliente (DEC-187 #1). `Destino` y `Solicitud.destinos` no cambian. `fecha_hora_servicio`: `date-time` UTC, `nullable`, como en `Solicitud` y `ViajeInterno`. Se actualiza la descripción de `seguirViaje`.
- `ViajeSeguimiento` también es la respuesta de `transicionarViajeCliente`: el `bff` llena `origen`, `destinos` y `fecha_hora_servicio` ahí igual que en `seguirViaje`, para refrescar sin un segundo GET. Se dice en la descripción de la operación.
- `VERSION` y `packages/api-client-ts/package.json` (y su lock) a `v0.1.0-tracer.59`. Regenerados Go y TS con `make generate`.

**Reglas del contrato:**
- Son datos del propio viaje del cliente, no la posición de la escolta (DEC-172 no cambia).
- `fecha_hora_servicio`: `null` y ausente significan «sin fecha de servicio». Los tres campos pueden venir ausentes mientras `pf-svc-bff` no los llene.
- Go: `FechaHoraServicio` es `*time.Time` sin `omitempty` (no hay patrón `x-go-type-skip-optional-pointer` en el repo), así que ausente y `null` se serializan igual (`null`). El consumidor no debe sobrescribir una fecha conocida con `null` si la respuesta no es una lectura completa; queda escrito en la descripción del campo.
- Textos de la audiencia Cliente y la posición (DEC-172 #5), solo descripciones, sin cambio de esquemas, `required`, tipos ni operaciones: `procesamiento.yaml` (cabecera, `listarPosicionesViaje` y `PosicionUnidad.direccion`) dice que la lectura es solo audiencia Interna y responde `403` a Cliente (`pf-svc-procesamiento` PR #76). `bff.yaml` (`seguirViaje`, `posicion`, `posiciones`, `PosicionCliente`, `PosicionEscoltaCliente`) dice que el `bff` no llena `posicion` ni `posiciones` para el cliente en `seguirViaje` ni en `transicionarViajeCliente`; los campos siguen en el esquema como opcionales y obsoletos y se retiran en una ola posterior. El diff de los generados cambia solo comentarios.
- Fuera de esta ola: `tracto` (DEC-167 #9, «después»), los indicadores de incidencia y emergencia (pendiente de DEC-167: viajes o casos) y `ViajeResumen`.

**Tarjeta:** https://trello.com/c/1QAt1sqi

**Condición de entrega:** ola que documenta comportamiento del `bff` (`seguirViaje` y `transicionarViajeCliente`); no se promueve a `-m` antes de que el PR de `pf-svc-bff` que llena los campos (aún sin número) esté fusionado en `-d` (git-workflow §2.2).

**Insumo para la ola de `ViajeResumen` (DEC-187):** compartir `DestinoCliente` (con `fecha_cita`, sin `arribo`); el tracto lo resuelve `operacion` (precedencia de DEC-167 #6 y orden en servidor de DEC-167 #12), no el `bff`.

**Compatibilidad:** aditiva. `breaking-openapi` pasa. Orden de despliegue: contrato, `bff`, `core`, frontend.

**Aviso al subir el pin del cliente Go (git-workflow §8):** sin renombres de constantes; no hay enums nuevos.

**Tags:** DOS al publicarse (git-workflow §9): `v0.1.0-tracer.59` y `packages/api-client-go/v0.1.0-tracer.59`, sobre el mismo commit de `-m`. No se crean en este PR.

## 2026-12-21 [docs] — README al día con el estado de `-d`

**Resumen:** El README seguía describiendo el corte `tracer.2`. Se alinea con `VERSION` (`tracer.56`), con los doce paquetes Go y con el tooling real.

**Cambios:**
- Sustituye «qué congela `tracer.2`» por «qué cubre» y deja `VERSION` y este CHANGELOG como fuente de la ola vigente.
- Agrega `procesamiento` (OpenAPI y cliente Go), `rompimientos/`, `breaking-gate`, `check-version-ts`, `test-breaking-gate` y los workflows de promoción.
- Corrige «nueve paquetes» a doce, los ejemplos de `go get` y las versiones de herramientas (Go 1.27, Node 24, buf 1.45.0).
- Documenta la allowlist de rupturas, el aviso de renombrado de enums al subir el pin y la regla de número de ola.

**Archivos modificados:**
- `README.md`
- `CHANGELOG.md`
## 2026-12-22 12:00 [tracer.58] — lectura de flota para el mapa del dashboard: `GET /api/v1/flota/estado-vivo` en `bff` y `listarEstadoVivoFlota` en `procesamiento` (DEC-179)

**Para quién:** `pf-svc-procesamiento` (sirve la lectura interna), `pf-svc-bff` (resuelve el alcance una vez y la expone), `pf-svc-core` (pin) y `pf-web-frontend-internal` (el mapa deja de leer viaje por viaje). `pf-web-frontend-client` no cambia: el cliente recibe `403`.

**Resumen:** ola aditiva. Una sola lectura devuelve los viajes en curso del alcance del usuario, agrupados por viaje, con las posiciones en la forma de `listarPosicionesViaje` y el canal de señal una vez. Forma, alcance y paginación decididos por el Lead el 2026-12-21 (DEC-179).

**Cambios:**
- `procesamiento.yaml`: operación `listarEstadoVivoFlota` (`GET /api/v1/flota/estado-vivo`, tag `flota`), solo audiencia Interna. Query: `alcance` (`todos` | `clientes`, obligatorio), `cliente_id` (repetido) y `cursor`. Esquemas `EstadoVivoFlota` y `ViajeEstadoVivo`. `info.version` a `0.1.0-tracer.58`.
- `bff.yaml`: misma operación pública (`listarEstadoVivoFlota`, query `cursor`), tag `flota`, con `PosicionUnidad` (incluye `movimiento`). Respuestas `200`, `400`, `401`, `403`, `409` (`alcance_excede_limite`) y `503`.
- `VERSION` y `packages/api-client-ts/package.json` (y su lock) a `v0.1.0-tracer.58`. Regenerados Go y TS con `make generate`.

**Reglas del contrato:**
- Viajes en curso (`EN_EMBARQUE`, `EN_TRANSITO`, `EN_DESTINO`, `EN_DESCARGA`) del alcance. Un viaje en curso sin posiciones viene con `posiciones` vacía.
- Alcance una vez por petición. `bff` evalúa audiencia y rol antes de llamar a nada. `jefe_operativo` y `administrador`: todos (`alcance=todos`). `monitorista`, `supervisor` y `coordinador`: sus clientes efectivos (`alcance=clientes`, DEC-149 #18). `reaccion`, `ejecutivo`, `cotizacion` y Cliente: `403`. `tracking` filtra por el `cliente_id` de su proyección. Sin `404`: lo fuera de alcance no aparece. `alcance` es explícito para que una lista vacía de clientes nunca se lea como «todos»: `clientes` sin ids responde `200` con `viajes` vacía; `todos` con `cliente_id` responde `400`.
- Cursor opaco (no legible como `viaje_id`; codifica el último viaje devuelto y no está atado al `alcance`), orden ascendente por `viaje_id`, hasta 200 viajes por página (`maxItems: 200`), sin parámetro de tamaño. La página que termina exactamente en el último viaje lleva `cursor_siguiente: null`; no hay página vacía de relleno. Se conservó `cursor_siguiente` obligatorio y `null`, el patrón del repo, en lugar de omitir el campo. Cursor inválido: `400`.
- Modelo de confianza: `bff` es el ÚNICO llamador de confianza de la ruta de `procesamiento`; `alcance` y `cliente_id` los fija `bff` a partir de «mis clientes» del token y nunca de la petición del usuario; la ruta no se publica por el gateway público. `cliente_id` lleva `maxItems: 150`; `bff` no parte por encima del tope (rompería orden y cursor) y rechaza con `409` y `codigo` `alcance_excede_limite`, no reintentable (condición permanente del usuario, no una caída; métrica propia, distinta de la de `procesamiento`). Cada página es su propio corte; no hay instantánea entre páginas.
- `generado_en` es el corte de la página; ninguna posición es posterior. `canal` va una vez (DEC-170); cada viaje trae `canal_afectado`. Con algún viaje afectado `canal` viene con `normal` o `caido`, salvo que aún no haya habido ciclo de sondeo (DEC-170 #17c): entonces se omite. Ausente con viajes afectados significa «sin información», nunca «normal»; el panel debe mostrar «sin información». Un `estado` de canal desconocido se trata como «sin aviso».
- `movimiento` lo calcula `bff` con el umbral de frescura leído una vez por petición; sin umbral se omite.
- Sin `vehicle_id`, `gps_id`, payload crudo, económico ni placas. `direccion` solo para audiencia Interna y nunca en logs.
- `503` en `bff` solo si `procesamiento` no responde, falla o vence el tiempo de espera; sin lectura parcial ni corte anterior. Si solo falta el canal no hay degradación: viene en la misma respuesta.
- Fuera: resaltado de incidencias y emergencias (el panel lo sigue tomando de donde lo toma hoy).

**Pruebas que deben traer los PR de servicio:** (a) `pf-svc-procesamiento`: la ruta `/api/v1/flota/estado-vivo` no está expuesta en el gateway público. (b) `pf-svc-bff`: nunca reenvía `alcance` ni `cliente_id` de la petición del usuario (los fija a partir de «mis clientes»), y rechaza con `409` `alcance_excede_limite` por encima de 150 clientes, con métrica distinta de la del `503`. (c) `pf-svc-procesamiento`: un cursor fabricado (por ejemplo, un base64 de un UUID) responde `400`.

**Preguntas abiertas (van en el PR, propuesta por confirmar por el Lead):** ver la descripción del PR: `503` solo si falla toda la lectura, `409` para más de 150 clientes; `maxItems` 150; `posiciones` vacía con `canal_afectado` que distingue «sin GPS enlazado»; cursor sin instantánea aceptable.

**Tope de 150 clientes (Lead, 2026-12-22):** el alcance mayor «puede ser más de 10 clientes distintos»; no hay dato más preciso. Se mantiene GET con `maxItems: 150`, sin variante POST por ahora. Si el alcance mayor se acerca a ~100 clientes efectivos, se añade la variante POST de lectura en una ola aditiva posterior (no es breaking).

**Decision-log al fusionar:** registrar como decisión de este PR la forma de `alcance` y el comportamiento por encima de 150 clientes (`409` `alcance_excede_limite`); DEC-179 no los trae.

**Condición de entrega:** ola que documenta comportamiento de servicios; no se promueve a `-m` antes de que `pf-svc-procesamiento` y `pf-svc-bff` estén en `-d` (git-workflow §2.2). PR siguientes: `procesamiento` (lectura sobre `unidad_viaje`; confirmar si reutiliza la caché por viaje de DEC-176 #1), `bff` (alcance una vez, `movimiento`, `409` y `503`), `core` (pin) y `pf-web-frontend-internal` (`usePosicionesViajes`).

**Compatibilidad:** aditiva. `breaking-openapi` contra `v0.1.0-tracer.56` (último tag) pasa. Orden de despliegue: contrato, `procesamiento`, `bff`, `core`, frontend.

**Aviso al subir el pin del cliente Go (git-workflow §8):** sin renombres de constantes. El enum del query `alcance` lleva `x-enum-varnames` prefijados (`AlcanceFlotaTodos`, `AlcanceFlotaClientes`); `estado` es `string` sin enum a propósito.

**Va después de `tracer.57`** (`ViajeInterno.cliente`, PR #201, ya en `-d`): rebasada sobre `-d`.

**Tags:** DOS al publicarse (git-workflow §9): `v0.1.0-tracer.58` y `packages/api-client-go/v0.1.0-tracer.58`, sobre el mismo commit de `-m`. No se crean en este PR.

## 2026-12-22 11:40 [tracer.57] — `ViajeInterno.cliente`: nombre del cliente en el detalle interno del viaje (DEC-184)

**Para quién:** `pf-svc-bff` (llena `cliente` en `obtenerViajeInterno`), `pf-svc-core` (pin) y `pf-web-frontend-internal` (muestra el nombre en el detalle). El portal del cliente no cambia.

**Resumen:** ola aditiva de un solo campo. El detalle del panel mostraba el `cliente_id` y la bandeja mostraba el nombre. `ViajeInterno` agrega `cliente` opcional con el esquema existente `ClienteViajeResumen` (el mismo de `ViajeResumen`) y conserva `cliente_id`. Decisión del Lead, opción A (DEC-184; tarjeta https://trello.com/c/DWMldTy0).

**Cambios:**
- `bff.yaml`: `ViajeInterno.cliente` (`readOnly`, opcional, `$ref` a `ClienteViajeResumen`). No cambia ningún otro esquema ni operación. `ClienteViajeResumen` queda igual: si falta `nombre`, el consumidor muestra el `id`.
- `VERSION` y `packages/api-client-ts/package.json` (y su lock) a `v0.1.0-tracer.57` / `0.1.0-tracer.57`. Regenerados Go y TS con `make generate` (`ViajeInterno.Cliente *ClienteViajeResumen` en Go; `cliente?` en TS).

**Reglas del contrato:**
- Solo audiencia Interna. Solo `obtenerViajeInterno` lo llena. `transicionarViaje`, `fijarEta` y `completarFechaHora` lo omiten: el panel que reemplace su detalle con ellas conserva el último `cliente` conocido y no lo borra cuando falta.
- Sin cliente en el viaje, `cliente` se omite y el detalle muestra «—».

**Condición de entrega:** ola que documenta comportamiento del `bff`; no se promueve a `-m` antes de que `pf-svc-bff` llene `cliente` en `obtenerViajeInterno` (git-workflow §2.2).

**Compatibilidad:** aditiva. `breaking-openapi` contra `v0.1.0-tracer.56` y `buf breaking` pasan; no hay `rompimientos/` nuevo. Un consumidor previo ignora el campo opcional.

**Aviso al subir el pin del cliente Go (git-workflow §8):** sin renombres de constantes de enum; el diff de `bff.gen.go` solo agrega líneas.

**Tags:** esta ola necesita DOS tags al publicarse (git-workflow §9): `v0.1.0-tracer.57` y `packages/api-client-go/v0.1.0-tracer.57`, sobre el mismo commit de `-m`. No se crean en este PR.

## 2026-12-10 12:59 [tracer.56] — aviso de canal de señal caído: campo `canal` en el detalle del viaje y en las posiciones, y lectura `obtenerCanalViaje` (E2-T15, DEC-170)

**Para quién:** `pf-svc-procesamiento` (calcula y expone el canal en la ruta nueva), `pf-svc-bff` (la llama y llena `canal`), `pf-svc-core` (pin) y `pf-web-frontend-internal` (aviso dentro del viaje). `pf-web-frontend-client` y las demás superficies del cliente no cambian.

**Resumen:** PR 1 de la tarea E2-T15 (E1-HU-041). Ola aditiva: un objeto opcional `canal` con el estado del canal de entrada de GPS, solo para los roles internos que ya leen posiciones. La forma (`canal`, `normal`/`caido`, `desde`), la ruta ligera y las reglas de ausencia fueron confirmadas por el Lead el 2026-12-10 (DEC-170 #17).

**Cambios:**
- `procesamiento.yaml`: operación nueva `obtenerCanalViaje` (`GET /api/v1/viajes/{id}/canal`), solo audiencia Interna (cualquier otra, incluida Cliente, recibe `403`). Devuelve únicamente `CanalSenal` (`estado`, `desde`): `200` en un viaje afectado, `204` si no está afectado, `404` si el viaje no existe en la proyección. Esquemas nuevos `CanalSenal` y `EstadoCanalSenal` (enum `normal`, `caido`, con `x-enum-varnames` prefijados). `PosicionesViaje` NO cambia y no hay excepción de audiencia Cliente. `info.version` a `0.1.0-tracer.56`.
- `bff.yaml`: los mismos esquemas y `canal` opcional en `ViajeDetalle` (`obtenerViajeInterno`, `/api/v1/viajes/{id}/detalle`) y en `PosicionesViaje` (`listarPosicionesViaje`, `/api/v1/viajes/{id}/posiciones`). `bff` lo llena con `procesamiento.obtenerCanalViaje`. El comentario de `ViajeDetalle` ya no lo llama espejo sin excepción: `canal` es propio del `bff`.
- `VERSION` y `packages/api-client-ts/package.json` (y su lock) a `v0.1.0-tracer.56` / `0.1.0-tracer.56`. Regenerados Go y TS con `make generate`.

**Reglas del contrato:**
- Afectado = viaje en curso con al menos una unidad con GPS enlazado. «En curso» son `EN_EMBARQUE`, `EN_TRANSITO`, `EN_DESTINO` y `EN_DESCARGA` (DEC-159).
- Un viaje afectado SIEMPRE trae `canal`: `normal` con el canal sano, `caido` con la falla (DEC-170 #10). `canal` ausente significa solo «sin información»: viaje sin GPS, no en curso, o `procesamiento` no respondió. Ya no se puede omitir con el canal sano. `canal` puede venir con `posiciones` vacías.
- `desde` (date-time UTC) solo con `caido`; el servicio nunca emite `caido` sin `desde`. Con `normal` se omite y el consumidor lo ignora si llega. Si llega `caido` sin `desde`, el consumidor muestra el aviso sin hora. Es el instante en que `tracking` detecta la falla (DEC-170 #14b), se muestra en `America/Mexico_City`. OpenAPI 3.0 no expresa «solo con `caido`» sin `oneOf`; queda como regla de comportamiento.
- Un `estado` que el consumidor no conoce se trata como «sin aviso».
- Si `procesamiento` no responde (error, `404`, `403` o tiempo de espera), `bff` responde `200` sin `canal`, con tiempo de espera propio y corto para esa llamada, registra el fallo con métrica (el `403` además como error) y no reutiliza un valor anterior. No se agrega `desconocido` al enum. Si el estado del detalle ya no es en curso, `bff` descarta el `canal`.
- `canal` no aparece en ninguna superficie del cliente: `procesamiento` solo lo sirve a la audiencia Interna (DEC-172 #5) y `bff` solo lo entrega en `obtenerViajeInterno` y `listarPosicionesViaje`, que responden `403` a `reaccion`, `ejecutivo` y `cotizacion`. Ninguna operación del portal (`seguirViaje`, `PosicionEscoltaCliente`) alcanza `CanalSenal`; verificado recorriendo los `$ref` de `bff.yaml`.
- `ViajeDetalle` también lo devuelven `transicionarViaje`, `fijarEta` y `completarFechaHora`. Sus respuestas omiten `canal`: el panel que reemplace su detalle con ellas debe conservar el `canal` que ya tenía (E2-T15 PR 4).

**Pendientes que esta ola no resuelve:** N de la detección de falla (DEC-170 #10); el valor del tiempo de espera de `bff` hacia `procesamiento`; la alarma «sin mensajes de entrada» para infra. Con `procesamiento` caído el panel no muestra aviso aunque la señal esté caída; es el costo aceptado de no agregar `desconocido`.

**Compatibilidad:** aditiva. `breaking-openapi` contra `v0.1.0-tracer.55` y `buf breaking` pasan; no hay `rompimientos/` nuevo. Orden de despliegue: contrato, `procesamiento`, `bff`, `core`; un consumidor previo ignora el campo opcional.

**Aviso al subir el pin del cliente Go (git-workflow §8):** sin renombres de constantes de enum. El enum nuevo `EstadoCanalSenal` tiene prefijo propio y ninguna constante publicada cambió (el diff de los `.gen.go` solo agrega líneas).

**Tags:** esta ola necesita DOS tags al publicarse (git-workflow §9): `v0.1.0-tracer.56` y `packages/api-client-go/v0.1.0-tracer.56`, sobre el mismo commit de `-m`. No se crean en este PR.

## 2026-12-07 15:28 [tracer.55] — alerta de pérdida de señal: eventos `sin_senal.*`, tiempo de alerta y `parametro.cambiado` (E2-T14, DEC-166)

**Para quién:** `pf-svc-procesamiento` (detecta por viaje, publica `sin_senal.*` y consume `parametro.cambiado`), `pf-svc-operacion` (consume `sin_senal.*` y abre y cierra `SIN_SENAL`), `pf-svc-catalogos` (guarda el tiempo de alerta y publica `parametro.cambiado`), `pf-svc-bff` (reenvía la lectura y la fijación) y `pf-web-frontend-internal` (ajuste del tiempo de alerta y condición en el viaje).

**Resumen:** PR 1 de la tarea E2-T14. Ola aditiva. Sin cambio de `CondicionAbierta` ni de `CondicionViaje` (ya traen `SIN_SENAL`) y sin ruta de historial de condiciones cerradas (pendiente en DEC-166).

**Cambios:**
- **Eventos nuevos** en `registro.tipos.yaml`, `INVENTARIO.md` y dos `.proto`, todos con sensibilidad `amplia`:
  - `sin_senal.detectado` y `sin_senal.recuperado` (productor `procesamiento`, consumidor durable `operacion`, agregado `viaje_id`; mensajes `SinSenalDetectado` y `SinSenalRecuperado` en `sin_senal.proto`). Nivel VIAJE, no de unidad (DEC-166 #13): `tracking` publica `detectado` cuando el viaje pasa de ninguna unidad sin señal a alguna, y `recuperado` cuando pasa de alguna a ninguna. Payload mínimo: `viaje_id`, `unidades_ids` y el instante (`detectado_en` / `recuperado_en`); sin coordenadas, dirección ni datos del vehículo de Motive. Idempotente por (`viaje_id`, tipo, instante); reglas del consumidor en las notas del contrato.
  - `parametro.cambiado` (productor `catalogos`, consumidor durable `procesamiento`, agregado `nombre`; mensaje `ParametroCambiado` en `parametro.proto`): `nombre` (`frescura_posicion` o `alerta_sin_senal`, cadena libre), `valor_segundos` (int32) y `cambiado_en`. Existe porque `procesamiento` no puede leer Catálogos (DEC-159 #16.13) y necesita dos valores. Cada PUT de cualquiera de los dos parámetros lo publica por outbox; `catalogos` republica el valor vigente de ambos al arrancar con su `cambiado_en` ORIGINAL (nunca now()); el consumidor es idempotente por (`nombre`, `cambiado_en`), gana el más reciente y, mientras no recibe ninguno, usa los valores iniciales (300 s y 60 s). Un parámetro nunca fijado no se republica.
  - **Regla de detección** (en los `.proto`, el registro y el inventario): por cada unidad de un viaje EN CURSO y según su última muestra, clasificada con las reglas 1, 4, 5 y 6 de `MovimientoEscolta` sin mirar la antigüedad. `en_marcha` cuenta como sin señal cuando pasa el tiempo de alerta (60 s) sin muestra nueva; `detenido` (motor encendido, 0 km/h) rige el umbral de frescura (300 s) en lugar del tiempo de alerta; `estacionado` (estado `off` y 0 km/h) NUNCA cuenta.
  - **Sensibilidad `amplia`** con el criterio del registro (identificadores e instantes, sin posición, ruta ni datos de personas). El tema reservado `[sin_senal, telemetria, push]` queda en `[telemetria, push]`.
- **`catalogos.yaml` y `bff.yaml`:** `obtenerUmbralAlertaSinSenal` (GET) y `fijarUmbralAlertaSinSenal` (PUT) en `/api/v1/parametros/alerta-sin-senal`; esquemas `UmbralAlertaSinSenal` y `UmbralAlertaSinSenalEntrada`, espejo de los del umbral de frescura (`umbral_segundos` entero, mínimo 1, máximo 2147483647; `actualizado_en` solo lectura). Valor inicial 60 s. Lectura para todos los roles internos y escritura solo para `administrador` y `coordinador`, con la guarda en `bff`; mismos códigos de error que el umbral de frescura (GET 200, 401, 403; PUT 200, 400, 401, 403).
- **`fijarUmbralFrescura`** (`catalogos.yaml` y `bff.yaml`): solo texto. Cambia el comportamiento, no la forma: cada PUT publica además `parametro.cambiado` (`nombre` `frescura_posicion`).
- `bff.yaml` (`MovimientoEscolta`): se reemplaza la nota «si `sin_senal` genera alerta sigue pendiente» por la aclaración de que el `sin_senal` de ese campo es solo de visualización y usa el umbral de frescura, mientras que la alerta es la condición `SIN_SENAL` con su propio tiempo.
- `VERSION` y `packages/api-client-ts/package.json` (y su lock) a `v0.1.0-tracer.55` / `0.1.0-tracer.55`, tras verificar que `-d`, `-q`, `-m`, los tags y los PR abiertos no tenían `.55`. Regenerados Go y TS con `make generate`.

**Notas del contrato (reglas de comportamiento fijadas antes del tag; las formas de los mensajes no cambian):**
- **Detección.** Usa EXACTAMENTE la regla `en_marcha` de DEC-165 #2: estado `moving` O velocidad mayor que 0 (`moving` con 0 km/h cuenta como en marcha). `detenido` es estado `on` con velocidad 0 y rige el umbral de frescura; `estacionado` es `off` con velocidad 0 y NUNCA cuenta; una muestra «omitida» no genera alerta. Borde estricto: cuenta cuando la antigüedad es MAYOR (`>`) que el plazo. La velocidad «0» es exactamente 0 (tolerancia 0; `null` no es 0), la misma regla para `bff` (`movimiento`) y `procesamiento` (detección); `bff.yaml` ya no deja la tolerancia a cada servicio.
- **Sin histéresis ni duración mínima.** DEC-166 #9 acepta unas 0,5 alertas por hora de manejo, que se cierran solas.
- **Estado de `tracking`.** `procesamiento` persiste por viaje el último `sin_senal.*` publicado (tipo, instante, `unidades_ids`) en la MISMA transacción que escribe el evento en el outbox (si cae entre persistir y publicar no se pierde el `detectado`) y no recalcula el instante de uno ya publicado: una reentrega republica el mismo contenido. También persiste los valores de `parametro.cambiado`: un reinicio no regresa a 300 s y 60 s, y la reconciliación usa los persistidos (los iniciales solo si nunca llegó ninguno). Al arrancar reconcilia el estado persistido con el real de cada viaje en curso y publica la transición faltante (por ejemplo un `recuperado` que no salió); un viaje que ya es terminal no publica nada. Así `detectado_en` es determinista aunque el plazo haya cambiado entre evaluaciones.
- **Piso de `detectado_en`.** `detectado_en` = max(`located_at` de la última muestra de la primera unidad en vencer + el plazo vigente, el último `recuperado_en` publicado del viaje + 1 µs, el instante en que la unidad entró al viaje). Es siempre posterior al mayor `cerrada_en`, así la regla 1 de `operacion` no descarta en silencio una alerta legítima. Secuencias que lo motivan: (a) D(t1), R(t2) y una reasignación mete una unidad con muestra vieja (`located_at + plazo` ≤ t2); (b) R(300) con muestra de `located_at` 290 y el tiempo de alerta baja de 60 s a 10 s, de modo que a los 305 s `detectado_en` sería 300, no posterior a `cerrada_en` 300. En ambas `tracking` creería haber publicado y `operacion` descartaría el evento sin reintento.
- **`recuperado_en`** = máximo entre el instante de causa y el `detectado_en` del evento abierto. Si la última unidad sin señal volvió a reportar: el `located_at` de la muestra con que volvió (la de `located_at` máximo entre las recibidas desde la evaluación anterior). Si dejó el viaje: `reasignado_en` de `viaje.reasignado`, `cambiado_en` de `enlace_motive.cambiado` o `cambiada_en` de `unidad.cambiada` (reasignación, cambio de enlace o de vehículo, unidad inactiva).
- **Término del viaje.** `operacion` cierra la condición `SIN_SENAL` abierta en la misma transacción en que el viaje pasa a un estado terminal (`CERRADO` o `CANCELADO_POR_CLIENTE`), con `cerrada_en` = max(el instante de esa transición, `abierta_en`). `procesamiento` NO publica `recuperado` por término del viaje; un viaje ya terminal al reconciliar no publica nada y un `recuperado` de un viaje terminal es no-op. `operacion` ignora un `detectado` cuando el viaje no está en curso (`EN_EMBARQUE`, `EN_TRANSITO`, `EN_DESTINO`, `EN_DESCARGA`).
- **Reglas del consumidor (`operacion`).** (1) `detectado` solo se aplica con el viaje en curso, sin fila abierta de `SIN_SENAL` y con `detectado_en` posterior al mayor `cerrada_en` previo de ese viaje y tipo; si no, se descarta. (2) `recuperado` solo se aplica con fila abierta y `recuperado_en` no menor que `abierta_en`; si no, se DESCARTA (sin fila abierta, viaje terminal, o `recuperado_en` menor que `abierta_en`: reentrega de un ciclo anterior). (3) La llave de idempotencia es (`viaje_id`, tipo de evento, instante); las reglas 1 y 2 bastan, sin registro de llaves aparte. (4) Un `detectado` reentregado tras su `recuperado` se descarta por el `cerrada_en`. (5) Término del viaje: `cerrada_en` = max(instante, `abierta_en`). `condicion_ya_abierta` (409) se trata como aplicado.
- **`parametro.cambiado`.** `catalogos` garantiza `cambiado_en` estrictamente creciente por `nombre` (si el reloj no supera al último, usa el último + 1 µs), sin empates. El PUT de ambos parámetros responde 400 con un valor mayor que 2147483647 (límite int32 del evento); es el comportamiento que `catalogos` ya tiene para el umbral de frescura y solo se documenta en `fijarUmbralFrescura` y `fijarUmbralAlertaSinSenal` (se quitó «sin máximo definido»).
- **Consumidores.** `viaje.condicion_abierta` y `viaje.condicion_cerrada` con `SIN_SENAL` llegarán por primera vez a `mensajeria` y `reportes`, que deben tolerarlo. Un consumidor nuevo de `sin_senal.*` (en particular `realtime`) exige una ola nueva y revisión de sensibilidad.
- **Nota de despliegue.** `catalogos` no debe publicar `parametro.cambiado` antes de que el fanout acepte el tipo. Se despliega primero el consumidor (`procesamiento`) y el fanout; después se reinicia `catalogos` para que republique el valor vigente de ambos parámetros. Hasta entonces `procesamiento` usa 300 s y 60 s. Después, `procesamiento` persiste los valores recibidos y un reinicio no los pierde. El `cambiado_en` con el +1 µs es el mismo `actualizado_en` que `catalogos` guarda, para que la republicación lleve el mismo instante.
- `INVENTARIO.md`: el encabezado decía `tracer.42`; ahora dice `tracer.55`.

**Pendientes que esta ola no resuelve:** qué ve el cliente (DEC-166 #8 y DEC-167 #16); ruta de historial de condiciones cerradas; notificación fuera del panel; cadencia de lectura de producción (DEC-166 #11); qué hacer con una muestra «omitida» (DEC-165). El cierre de `SIN_SENAL` al término del viaje ya no es pendiente: lo fija esta ola.

**Compatibilidad:** aditiva. `breaking-openapi` contra `v0.1.0-tracer.54` y `buf breaking` contra `pf-contracts-m` pasan; no hay `rompimientos/` nuevo.

**Aviso al subir el pin del cliente Go (git-workflow §8):** sin renombres de constantes de enum. La ola no agrega ningún enum a OpenAPI: `nombre` de `parametro.cambiado` es una cadena libre y los esquemas nuevos son enteros y fechas. Se comparó el conjunto de constantes de enum de los `.gen.go` contra `pf-contracts-d` y no cambió ninguna. Verificado con `go build ./...` en copias desechables de `pf-svc-catalogos`, `pf-svc-bff`, `pf-svc-operacion` y `pf-svc-procesamiento` con `replace` local al `api-client-go` generado.

**Tags:** esta ola necesita DOS tags al publicarse (git-workflow §9): `v0.1.0-tracer.55` y `packages/api-client-go/v0.1.0-tracer.55`, sobre el mismo commit de `-m`. No se crean en este PR.

## 2026-12-07 12:05 [tracer.54] — movimiento de la escolta y dirección de la posición (E2-T13, DEC-165)

**Para quién:** `pf-svc-bff` (calcula `movimiento` y lo reenvía), `pf-svc-procesamiento` (guarda y expone `direccion`; calcula la posición actual), `pf-web-frontend-internal` (panel: movimiento y dirección) y `pf-web-frontend-client` (portal: movimiento, sin dirección).

**Resumen:** PR 1 de la tarea E2-T13. Ola aditiva: `movimiento` aparte de `frescura` y `direccion` (opcional) solo en la lectura del panel. Sin eventos nuevos ni cambio de mensajes.

**Cambios:**
- `contracts/openapi/bff.yaml`: esquema nuevo `MovimientoEscolta` (enum `en_marcha`, `detenido`, `estacionado`, `sin_senal`) con la tabla total y determinista de DEC-165 #2 en su descripción: una salida (o «omitido») por cada combinación de estado (`on`, `off`, `moving`, ausente, desconocido) × velocidad (0, >0, `null`) × antigüedad (dentro, fuera del umbral), con orden de evaluación explícito. Sin umbral de Catálogos `movimiento` se omite salvo `estacionado`. `x-enum-varnames` con prefijo (`MovimientoEnMarcha`, `MovimientoDetenido`, `MovimientoEstacionado`, `MovimientoSinSenal`). Campo `movimiento` en `PosicionEscoltaCliente` (lo que ve el cliente en `posiciones` del seguimiento) y en `PosicionUnidad` (lo que ve el panel en `listarPosicionesViaje`). Opcional: se omite cuando la tabla da «omitido» o no hay umbral. Lo calcula `bff` con el último `estado_vehiculo`, la velocidad y el umbral de frescura de Catálogos; `tracking` no lo calcula. El enum `frescura` NO cambia (DT-35).
- `bff.yaml` y `procesamiento.yaml`: `direccion` (string, nullable, OPCIONAL como `rumbo` y `velocidad`) solo en `PosicionUnidad`, la lectura del panel interno. Es la dirección legible que manda Motive; sensible igual que las coordenadas. No existe en `PosicionEscoltaCliente`. En `procesamiento.listarPosicionesViaje`, que responde a Interna y a Cliente con la misma forma, con audiencia Cliente `direccion` es SIEMPRE `null`; solo la audiencia Interna con los roles que ya leen posiciones recibe su valor. Motivo: el cliente Go generado serializa `direccion` sin `omitempty`, así que no se puede omitir la clave; `null` es igual de seguro y no exige un tipo de respuesta aparte.
- `procesamiento.yaml`: la descripción de `listarPosicionesViaje` aclara (DEC-165 #4) que la regla de «muestra anterior al enlace queda sin unidad» aplica a la serie y a la traza del viaje, no a la posición actual: ésta usa la última muestra del vehículo enlazado aunque sea anterior al enlace, y una unidad no muestra la posición de un vehículo que ya no es suyo. `info.version` a `0.1.0-tracer.54`. `movimiento` no entra aquí.
- `enlace_motive.proto`, `unidad.proto` e `INVENTARIO.md`: la misma aclaración, solo en comentarios. Los mensajes no cambian; los `.pb.go` y `_pb.ts` solo cambian en comentarios.
- `bff.yaml` (`MovimientoEscolta`): aclaración de texto, sin cambio de forma. Con el motor apagado la posición actual del proveedor deja de actualizarse (se queda en el evento de apagado), aunque el gateway sigue mandando un punto cada 5 minutos que esa lectura no refleja. Antes decía que el vehículo «deja de reportar», lo cual era inexacto. Regenerados Go y TS con `make generate`.
- `VERSION` y `packages/api-client-ts/package.json` (y su lock) a `v0.1.0-tracer.54` / `0.1.0-tracer.54`, tras verificar que `-d`, `-q`, `-m` y los tags no tenían `.54`. Regenerados Go y TS con `make generate`.

**Notas del contrato:** `estacionado` no tiene tope de antigüedad por decisión del Lead; una pérdida de señal con el motor apagado no se distingue de estar estacionado. La dirección legible puede coincidir con un domicilio o una instalación y solo se entrega con los roles que ya leen coordenadas. «Estacionado desde HH:MM» usa la hora de `located_at` de la última muestra en `America/Mexico_City`. `PosicionNormalizada` (evento) no cambia: hoy `ingest` y `procesamiento` intercambian un tipo Go interno del mismo desplegable y la dirección sale del payload crudo.

**Pendientes de DEC-165 que esta ola no resuelve:** si `off` significa siempre estacionado (inferido de un caso, B2474); si `sin_senal` genera alerta; los textos del cliente de `en_marcha`, `detenido` y `sin_senal`. No se guardan ni exponen datos del conductor (#6).

**Compatibilidad:** aditiva. `breaking-openapi` contra `v0.1.0-tracer.53` (`compatible`; `direccion` requerida en una respuesta no lo marca) y `buf breaking` contra `pf-contracts-m` pasan; no hay `rompimientos/` nuevo. Efecto en consumidores: `direccion` es opcional y nullable, así que un productor anterior que no la manda sigue siendo válido y los fixtures TS de `PosicionUnidad` no necesitan el campo. En Go es `*string` sin `omitempty`: un `nil` serializa `null` por sí solo; para la audiencia Cliente el servicio deja el campo en `nil` (`null`), sin tipo de respuesta aparte.

**Aviso al subir el pin del cliente Go (git-workflow §8):** sin renombres de constantes de enum. Se verificó comparando las constantes de enum de los paquetes `.gen.go` de OpenAPI de `tracer.53` contra `tracer.54`: ninguna cambió de nombre. `sin_senal` solo existía como texto de condición, no como enum de OpenAPI, y `MovimientoEscolta` es un solo componente referenciado por los dos esquemas (no se duplica el enum). Constantes nuevas en `bff`: `MovimientoEnMarcha`, `MovimientoDetenido`, `MovimientoEstacionado`, `MovimientoSinSenal` (tipo `MovimientoEscolta`, nombres fijados con `x-enum-varnames`): un enum futuro con los mismos valores no las renombra. Verificado con `go build ./...` en copias desechables de `pf-svc-bff`, `pf-svc-procesamiento`, `pf-svc-catalogos` y `pf-svc-operacion` con `replace` local al `api-client-go` generado.

**Tags:** esta ola necesita DOS tags al publicarse (git-workflow §9): `v0.1.0-tracer.54` y `packages/api-client-go/v0.1.0-tracer.54`, sobre el mismo commit de `-m`. No se crean en este PR.

## 2026-12-04 15:50 [tracer.53] — enlace de vehículos de Motive y eventos de enlace y unidad (E2-T12, DEC-163)

**Para quién:** `pf-svc-catalogos` (guarda el enlace por vigencia y publica `enlace_motive.cambiado`), `pf-svc-operacion` (publica `unidad.cambiada`), `pf-svc-procesamiento` (consume ambos y expone los vehículos de Motive sin enlazar), `pf-svc-bff` y `pf-web-frontend-internal` (ficha del vehículo y lista «sin enlazar»).

**Resumen:** PR 1 de 5 de E2-T12 (diseño final tras la revisión semántica del PR #187). Ola aditiva con el contrato del enlace de DEC-163: opción A, eventos con datos (#16). `catalogo.actualizado` no cambia. La unidad no va en el enlace: sale del roster (#2). Sin VIN en el catálogo (#6).

**Cambios:**
- Eventos nuevos en `registro.tipos.yaml`, `INVENTARIO.md` y dos `.proto`, ambos con `consumidores_durables: [procesamiento]`: `enlace_motive.cambiado` (productor `catalogos`, agregado `enlace_id`, mensaje `EnlaceMotiveCambiado` en `enlace_motive.proto`) y `unidad.cambiada` (productor `operacion`, agregado `unidad_id`, mensaje `UnidadCambiada` en `unidad.proto`).
- `enlace_motive.cambiado` lleva la fila completa de la vigencia (`enlace_id`, `fuente`, `vehicle_id`, `vehiculo_id`, `vigente_desde`, `vigente_hasta` ausente si sigue abierta, `causa`, `cambiado_en`). La vigencia es el intervalo semiabierto `[vigente_desde, vigente_hasta)`. Un cambio por PUT publica dos eventos (cierre del `enlace_id` viejo y apertura de uno nuevo); el consumidor resuelve en el instante t por intervalos, no por orden de llegada, y si dos intervalos se traslapan por llegada desordenada gana el de `vigente_desde` más reciente. `causa` de toda fila (apertura y cierre): `alta`, `cambio`, `quitado`, `baja_vehiculo`, `republicacion`.
- `unidad.cambiada` lleva el estado completo de la unidad (`unidad_id`, `vehiculo_id`, `activa`, `cambiada_en`). `procesamiento` conserva la SECUENCIA de estados por unidad, no solo el último: la unidad vigente de un vehículo en t es la unidad cuyo estado más reciente con `cambiada_en` <= t tiene ese `vehiculo_id` y `activa`; con dos candidatas gana la de `cambiada_en` más reciente. Así una muestra tardía se atribuye por su `located_at`. Sin `vehiculo_id_anterior`.
- **Estado inicial:** al arrancar, `catalogos` y `operacion` republican el estado vigente con el MISMO evento y conservando el `cambiado_en` / `cambiada_en` ORIGINAL (nunca now()). El consumidor es idempotente por (agregado, `cambiado_en` / `cambiada_en`). El enlace suma la causa `republicacion`; la unidad no necesita campo nuevo.
- **Cierre tras la re-revisión (PR #187, última oportunidad antes del tag):**
  - `listarEnlacesMotive` (`catalogos` y `bff`): orden estable por `enlace_id` ascendente, cursor por `enlace_id`; el cursor solo vale con el mismo `solo_vigentes` con que se obtuvo.
  - Muestra anterior al primer estado de la unidad (o al primer enlace del vehículo): queda sin unidad / sin enlace, no se adivina. Las vigencias cerradas previas al despliegue no se republican; solo el estado vigente.
  - Origen de `cambiada_en` al republicar el roster: último cambio de `vehiculo_id` o `activa` si `operacion` lo conoce; si no, el instante de la republicación inicial (única excepción a «nunca now()»), y las muestras anteriores quedan sin unidad. Un cambio solo de custodios o cliente no mueve `cambiada_en`.
  - Precedencia de errores en `crearEnlaceMotive` y `cambiarEnlaceMotive` (`catalogos` y `bff`): `404` si el vehículo no existe, `409` si está `inactiva`, luego las reglas del enlace.
  - Empates: `operacion` garantiza `cambiada_en` estrictamente creciente por `unidad_id`; entre dos unidades empatadas gana la de `unidad_id` mayor (lexicográfico).
  - En un PUT, el `vigente_hasta` del enlace cerrado es igual al `vigente_desde` del nuevo.
  - `pattern: '^\S+$'` se conserva; la descripción avisa que el servidor también rechaza espacios Unicode (p. ej. NBSP) porque el `\S` de Go y el de JS difieren.
  - `sugerencias` (`bff`) es siempre un arreglo: el servicio devuelve `[]`, nunca `null`.
  - Textos: «armada con» en `procesamiento.yaml` y quiebres de renglón en `bff.yaml` y `catalogos.yaml`.
- **Sensibilidad: amplia** en ambos. Mismo criterio que `catalogo.actualizado` y `viaje.*`: llevan identificadores y vigencias de configuración, no posición, ruta ni datos de personas. La restricción de `posicion.normalizada` viene de que es ubicación en vivo; el enlace solo dice qué `vehicle_id` opaco corresponde a qué vehículo.
- `contracts/openapi/catalogos.yaml`: `/api/v1/vehiculos/{id}/enlace-motive` con `obtenerEnlaceMotiveVehiculo` (GET, vigente más historia), `crearEnlaceMotive` (POST, 201), `cambiarEnlaceMotive` (PUT, 200, idempotente si el `vehicle_id` ya es el vigente) y `quitarEnlaceMotive` (DELETE, 204, cierra la vigencia sin borrarla); además `/api/v1/enlaces-motive` con `listarEnlacesMotive` (GET, solo vigentes por defecto con `solo_vigentes`, paginada por cursor) para que `bff` sepa qué vehículos tienen enlace sin N+1. Errores: `400` si `vehicle_id` va vacío o con espacios, `404` si el vehículo del catálogo no existe o no tiene enlace vigente (cambiar y quitar), `409` si el vehículo está `inactiva` (crear y cambiar), si el vehículo de Motive ya está enlazado a otro vehículo vigente o, al crear, si el vehículo ya tiene enlace vigente. Esquemas `EnlaceMotive` (`causa_cierre` requerida y nulable, igual que `vigente_hasta`), `EnlaceMotiveEntrada` (`vehicle_id` con `minLength: 1` y `pattern: '^\S+$'`), `EnlaceMotiveVehiculo`, `PaginaEnlacesMotive`. `actualizarVehiculo` documenta que pasar a `inactiva` cierra el enlace vigente (`causa_cierre` `baja_vehiculo`, DEC-163 #10) y que reactivar NO restituye el enlace.
- `contracts/openapi/procesamiento.yaml`: `GET /api/v1/vehiculos-motive/sin-enlazar` (`listarVehiculosMotiveSinEnlazar`), paginada por cursor, solo audiencia Interna; orden estable por `vehicle_id` ascendente y cursor por `vehicle_id` (`ultima_muestra_en` es solo un dato); lo calcula `procesamiento` con su copia del enlace vigente. La descripción de la API ya no dice «No expone `vehicle_id`»: solo esta ruta, y solo a la audiencia Interna, lo expone. `VehiculoMotiveVisto`: `vehicle_id`, `number`, `vin` (ambos nulables), `primera_muestra_en` y `ultima_muestra_en` (`received_at`). Sale de lo que `tracking` ya recibió (#15). `info.version` a `0.1.0-tracer.53`.
- `contracts/openapi/bff.yaml`: las mismas cuatro operaciones del enlace, `listarEnlacesMotive` y `listarVehiculosMotiveSinEnlazar`, esta con `sugerencias` (arreglo, vacío si no hay) por número económico contra `catalogos.vehiculo.economico` (`SugerenciaEnlaceMotive`): admite varias coincidencias por económico repetido y el panel decide; solo se sugieren vehículos activos y sin enlace vigente. La regla de comparación la define `bff`, no el contrato (por defecto sin distinguir mayúsculas ni espacios en los extremos). Confirmar una sugerencia es `crearEnlaceMotive`. Solo audiencia Interno; crean, cambian, quitan y leen `administrador`, `coordinador` y `jefe_operativo` (#3). El resto de los roles internos y el Cliente reciben `403`.
- `contracts/openapi/operacion.yaml`: solo descripción de `crearUnidad` y `modificarUnidad` (publican `unidad.cambiada`). Sin cambio de esquema.
- `VERSION` y `packages/api-client-ts/package.json` a `v0.1.0-tracer.53` / `0.1.0-tracer.53`, tras verificar que `-d`, `-q`, `-m` y los tags no tenían `.53`. Regenerados Go y TS con `make generate`.

**Pendientes de DEC-163 que esta ola no resuelve:** quién lee el enlace entre los demás roles internos (queda restringido a los tres que lo editan); la implementación de la republicación al arrancar en `catalogos` y `operacion` (el contrato ya la fija; el cómo se define en sus PR). Cerrados en esta ola: enlazar un vehículo dado de baja responde `409`; la regla de comparación del económico es de `bff`, no del contrato.

**Compatibilidad:** aditiva. `breaking-openapi` contra `v0.1.0-tracer.52` y `buf breaking` contra `pf-contracts-m` pasan; no hay `rompimientos/` nuevo.

**Aviso al subir el pin del cliente Go (git-workflow §8):** sin renombres de constantes de enum. Se evitó a propósito el enum `fuente` (`motive`) en los esquemas HTTP, que habría colisionado con `PosicionUnidad.fuente` en `procesamiento` y prefijado constantes; `fuente` y `causa` son cadenas. Verificado con `go build ./...` en copias desechables de `pf-svc-catalogos`, `pf-svc-bff`, `pf-svc-operacion` y `pf-svc-procesamiento` con `replace` local al `api-client-go` generado: los cuatro compilan. Tipos nuevos en `procesamiento`: además de los de la lista, aparecen los alias `Cursor` y `SolicitudInvalida`.

**Tags:** esta ola necesita DOS tags al publicarse (git-workflow §9): `v0.1.0-tracer.53` y `packages/api-client-go/v0.1.0-tracer.53`, sobre el mismo commit de `-m`. No se crean en este PR.

**Verificación:** ver el PR. `make contract-tests` queda pendiente: requiere un tag publicado.

**Archivos modificados:** `contracts/openapi/bff.yaml`, `contracts/openapi/catalogos.yaml`, `contracts/openapi/procesamiento.yaml`, `contracts/openapi/operacion.yaml`, `contracts/events/registro.tipos.yaml`, `contracts/events/INVENTARIO.md`, `contracts/events/ai27/eventos/v1/enlace_motive.proto` (nuevo), `contracts/events/ai27/eventos/v1/unidad.proto` (nuevo), `packages/api-client-go/{bff,catalogos,procesamiento,registro}/*.gen.go`, `packages/api-client-go/eventos/ai27/eventos/v1/{enlace_motive,unidad}.pb.go` (nuevos), `packages/api-client-ts/src/openapi/{bff,catalogos,operacion,procesamiento}.gen.ts`, `packages/api-client-ts/src/registro/registro.gen.ts`, `packages/api-client-ts/src/eventos/ai27/eventos/v1/{enlace_motive,unidad}_pb.ts` (nuevos), `packages/api-client-ts/package.json`, `VERSION` y `CHANGELOG.md`.

## 2026-12-03 15:55 [tracer.52] — seguimiento del cliente con escolta de varias unidades y umbral de frescura (DEC-159, corte D)

**Para quién:** `pf-svc-bff` (arma `posiciones` y calcula la frescura), `pf-svc-catalogos` (dueño del umbral), `pf-svc-procesamiento` (acepta audiencia Cliente en `listarPosicionesViaje`), `pf-web-frontend-client` (mapa de la escolta) y `pf-web-frontend-internal` (pantalla del umbral).

**Resumen:** ola aditiva del corte D de DEC-159 (#16.12 y #16.13). `ViajeSeguimiento` gana `posiciones` (una por unidad de la escolta, sin identificadores internos) y marca `posicion` como obsoleta. Catálogos suma el umbral de frescura como parámetro operativo y `bff` lo espeja para el panel. `procesamiento` documenta que acepta la audiencia Cliente con guarda por tenant. No cambia ningún evento.

**Cambios:**
- `contracts/openapi/bff.yaml`, `ViajeSeguimiento` (la usan `seguirViaje` y `transicionarViajeCliente`): `posiciones` OPCIONAL, lista de `PosicionEscoltaCliente` (`orden` >= 1, `lat`, `lon`, `located_at`, `rumbo` y `velocidad` opcionales y nulables, 0 es un valor real, `frescura`). Sin `unidad_id`, `vehicle_id`, `gps_id`, placas, número económico ni payload. Vacía o ausente si el viaje no está en curso. `posicion` queda `deprecated: true` (se conserva por compatibilidad). Documenta que `bff` calcula la frescura con el umbral de Catálogos comparando contra `located_at`, que la etiqueta «Sin actualizar · hace N min» es texto del front y que sin posiciones en un viaje *En camino* el front muestra «Ubicación no disponible por el momento».
- `contracts/openapi/catalogos.yaml`: `GET` y `PUT /api/v1/parametros/frescura-posicion` (`obtenerUmbralFrescura`, `fijarUmbralFrescura`). `UmbralFrescura` (`umbral_segundos` entero >= 1, sin máximo; `actualizado_en` solo lectura) y `UmbralFrescuraEntrada`. Valor inicial documentado: 300 s (5 min), propuesta aceptada por el Lead, no un valor medido. Errores `400`, `401` y `403`.
- `contracts/openapi/bff.yaml`: espejo de esas dos operaciones para el panel, solo audiencia Interno. Leen todos los roles internos; escriben `administrador` y `coordinador` (DEC-152); el resto, `403`. El Cliente nunca recibe el umbral.
- `contracts/openapi/procesamiento.yaml`, `listarPosicionesViaje`: acepta audiencia Interna y Cliente. Con Cliente solo responde si el `cliente_id` del viaje en la proyección coincide con el tenant del token; si no, `404` para no revelar su existencia. Declara `403` para otra audiencia (DT-32 punto 3). La respuesta es la misma; `bff` la mapea a la forma del cliente. `bff.listarPosicionesViaje` (panel) no cambia.
- `contracts/events/INVENTARIO.md`: nota de que `catalogo.actualizado` también lo emite el parámetro (`entidad` `parametro`, `entidad_id` `frescura-posicion`). El evento y el registro no cambian. `bff` no es consumidor durable de `catalogo.actualizado`; si se quiere invalidar su caché por evento y no por vencimiento, es un cambio de registro aparte.
- `VERSION` y `packages/api-client-ts/package.json` a `v0.1.0-tracer.52` / `0.1.0-tracer.52`, tras verificar que `-d`, `-q`, `-m` y los tags no tenían `.52`. Regenerados Go y TS con `make generate`.

**Compatibilidad:** aditiva. Propiedad opcional nueva, operaciones y schemas nuevos, `403` declarado en una operación de servicio a servicio. `posicion` sigue presente.

**Aviso al subir el pin del cliente Go (git-workflow §8):** sin renombres de constantes existentes. `PosicionEscoltaCliente.frescura` declara `x-go-type: PosicionClienteFrescura`, así que reutiliza el tipo y las constantes `EnVivo` y `Stale` de tracer.50 (un segundo enum con los mismos valores las habría prefijado, y extraer un componente compartido habría renombrado el tipo). Tipos nuevos en `bff`: `PosicionEscoltaCliente`, `UmbralFrescura`, `UmbralFrescuraEntrada`; en `catalogos`: `UmbralFrescura`, `UmbralFrescuraEntrada`. Sin constantes de enum nuevas. En Go, el comentario de `ViajeSeguimiento.Posicion` pasa a llevar «Deprecated:».

**Tags:** esta ola necesita DOS tags al publicarse (git-workflow §9): `v0.1.0-tracer.52` y `packages/api-client-go/v0.1.0-tracer.52`, sobre el mismo commit de `-m`. No se crean en este PR.

**Verificación:** ver el PR. `make contract-tests` queda pendiente: requiere un tag publicado.

**Archivos modificados:** `contracts/openapi/bff.yaml`, `contracts/openapi/catalogos.yaml`, `contracts/openapi/procesamiento.yaml`, `contracts/events/INVENTARIO.md`, `packages/api-client-go/bff/bff.gen.go`, `packages/api-client-go/catalogos/catalogos.gen.go`, `packages/api-client-go/procesamiento/procesamiento.gen.go`, `packages/api-client-ts/src/openapi/bff.gen.ts`, `packages/api-client-ts/src/openapi/catalogos.gen.ts`, `packages/api-client-ts/src/openapi/procesamiento.gen.ts`, `packages/api-client-ts/package.json`, `VERSION` y `CHANGELOG.md`.

## 2026-12-03 11:53 [tracer.51] — contrato de posiciones del viaje para el panel interno (DEC-159, corte C)

**Para quién:** `pf-svc-procesamiento` (sirve `listarPosicionesViaje` y consume los eventos de `viaje`), `pf-svc-bff` (único consumidor del contrato interno y expositor de la ruta) y `pf-web-frontend-internal` (mapa de la escolta).

**Resumen:** ola aditiva. `procesamiento` suma una superficie HTTP interna con la última posición de cada unidad de la escolta de un viaje, `bff` la expone a la audiencia Interna con guarda de rol y alcance, y el registro de eventos declara a `procesamiento` como consumidor durable de los eventos de `viaje` que necesita para proyectar la asignación y el estado. No se agregan eventos ni campos de eventos.

**Cambios:**
- `contracts/events/registro.tipos.yaml` e `INVENTARIO.md`: `procesamiento` entra a `consumidores_durables` de `viaje.creado`, `viaje.asignado`, `viaje.reasignado` y `viaje.estado_cambiado`. Nada más cambia en eventos.
- `contracts/openapi/procesamiento.yaml` (nuevo, servicio a servicio): `GET /api/v1/viajes/{id}/posiciones` (`listarPosicionesViaje`) responde `PosicionesViaje` (`viaje_id`, `posiciones`). `PosicionUnidad`: `unidad_id`, `fuente` (`motive`), `objeto` (`unidad`), `lat`, `lon`, `located_at`, `received_at`, `rumbo` y `velocidad` opcionales y nulables (0 es un valor real) y `estado_vehiculo` opcional. Una posición por unidad de la escolta; lista vacía si el viaje no está en curso (`EN_EMBARQUE`, `EN_TRANSITO`, `EN_DESTINO`, `EN_DESCARGA`) o sin posiciones. Errores: `401` y `404` (viaje inexistente en la proyección). Sin campo de frescura (DEC-159 #16.9): la antigüedad la calcula el consumidor desde `located_at`. No expone `vehicle_id`, `gps_id` ni payload.
- `contracts/openapi/bff.yaml`: `GET /api/v1/viajes/{id}/posiciones` (`listarPosicionesViaje`) con los schemas `PosicionesViaje` y `PosicionUnidad` espejados (convención del repo: cada spec lleva sus schemas). Solo audiencia Interna (el Cliente recibe `403`, como en `obtenerFicha` y `listarGps`); `jefe_operativo` y `administrador` sobre todos los viajes; `monitorista`, `supervisor` y `coordinador` solo sobre viajes de sus clientes (fuera de alcance, `404`); `reaccion`, `cotizacion` y `ejecutivo` reciben `403` (DEC-158; Reacción se habilita después, DEC-159 #16.9).
- Codegen: `procesamiento` se agrega a `scripts/generar.sh`, `scripts/breaking-openapi.sh`, `scripts/check-tags.sh`, `scripts/contract-tests.sh` y al `lint-openapi` del `Makefile`. Nuevos `packages/api-client-go/procesamiento` y `packages/api-client-ts/src/openapi/procesamiento.gen.ts` (el subpath `./openapi/*` de `exports` ya lo cubre).
- `VERSION` y `packages/api-client-ts/package.json` a `v0.1.0-tracer.51` / `0.1.0-tracer.51`, tras verificar que `-d`, `-q`, `-m` y los tags no tenían `.51`.

**Compatibilidad:** aditiva. Operación y spec nuevos; `consumidores_durables` ampliado. El spec `procesamiento` no tiene línea base en la release anterior, así que `breaking-openapi` lo omite.

**Aviso al subir el pin del cliente Go (git-workflow §8):** sin renombres de constantes existentes (el diff de `bff.gen.go` solo agrega líneas). Se agregan `Motive` y `PosicionUnidadObjetoUnidad` en `bff`.

**Tags:** esta ola necesita DOS tags al publicarse (git-workflow §9): `v0.1.0-tracer.51` y `packages/api-client-go/v0.1.0-tracer.51`, sobre el mismo commit de `-m`. No se crean en este PR.

**Verificación:** ver el PR. `make contract-tests` queda pendiente: requiere un tag publicado.

**Archivos modificados:** `contracts/events/registro.tipos.yaml`, `contracts/events/INVENTARIO.md`, `contracts/openapi/procesamiento.yaml`, `contracts/openapi/bff.yaml`, `packages/api-client-go/procesamiento/procesamiento.gen.go`, `packages/api-client-go/bff/bff.gen.go`, `packages/api-client-go/registro/registro.gen.go`, `packages/api-client-ts/src/openapi/procesamiento.gen.ts`, `packages/api-client-ts/src/openapi/bff.gen.ts`, `packages/api-client-ts/src/registro/registro.gen.ts`, `packages/api-client-ts/package.json`, `scripts/generar.sh`, `scripts/breaking-openapi.sh`, `scripts/check-tags.sh`, `scripts/contract-tests.sh`, `Makefile`, `VERSION` y `CHANGELOG.md`.

## 2026-12-02 13:53 [tracer.50] — posición GPS normalizada (DEC-159) y documentación de roles absorbida (DEC-158)

**Para quién:** `pf-svc-procesamiento` (productor y único consumidor durable de `posicion.normalizada`), `pf-svc-bff` y `pf-web-frontend-client` (lectura de la posición en `seguirViaje`), y los consumidores de la documentación de roles de DEC-158 absorbida en esta ola.

**Resumen:** ola aditiva de la posición GPS de Motive (DEC-159): nueva familia de eventos `posicion` con el hecho interno `posicion.normalizada`, y `ViajeSeguimiento` del `bff` con `posicion` opcional para el cliente. Absorbe la documentación de roles de DEC-158 que ya estaba en `-d` (PR #177). No activa `sin_senal`, `telemetria`, `push` ni `realtime`; no agrega endpoint interno de posición ni cambia contratos de Reacción.

**Cambios:**
- `contracts/events/ai27/eventos/v1/posicion.proto` (nuevo): `PosicionNormalizada` con `fuente`, `objeto`, `vehicle_id`, `gps_id`, `unidad_id`, `viaje_id`, `cliente_id`, `lat`, `lon`, `located_at`, `received_at`, `rumbo`, `velocidad`, `estado_vehiculo` y `dedup_key`. Los identificadores opcionales viajan vacíos cuando no aplican, siguiendo la convención de los `.proto` existentes. `rumbo` y `velocidad` son `optional double` de proto3: 0 es un valor real (norte / unidad detenida) y la ausencia queda distinguible. El payload crudo NO viaja por el bus: se conserva completo en el almacenamiento de `procesamiento`; el número 15 queda reservado. Clave de orden compuesta (DEC-159 #10): `unidad_id` cuando existe; si no, `fuente` + `vehicle_id`; `Sobre.agregado_id` se llena con `unidad_id` o, en su ausencia, con `motive:<vehicle_id>`, y nunca queda vacío.
- `contracts/events/registro.tipos.yaml`: `posicion.normalizada` v1, productor `procesamiento`, consumidores durables `[procesamiento]`, agregado `unidad_id si existe, si no fuente + vehicle_id`, sensibilidad `restringida` (interna; no se difunde a clientes). `INVENTARIO.md` suma la fila, la nota de familia y la aclaración de que `sin_senal`, `telemetria`, `push` y `realtime` siguen fuera. El transporte concreto se define con ADR 2; el contrato solo fija la sensibilidad y NO usa `SobreVivo`, que es para entrega de realtime con destinatarios.
- `contracts/openapi/bff.yaml`: `ViajeSeguimiento.posicion` OPCIONAL (`nullable`, no entra a `required`) con `objeto`, `unidad_id`, `lat`, `lon`, `located_at`, `recibida_at`, `rumbo`/`velocidad` opcionales y `frescura` `[en_vivo, stale]`. `rumbo` y `velocidad` documentan que 0 es un valor válido, no ausencia. No expone `vehicle_id`, `gps_id` ni payload. La ausencia (`null` o campo omitido) queda documentada: posición no atribuida o inexistente nunca se expone. `transiciones-cliente` reutiliza `ViajeSeguimiento`, así que hereda el campo opcional; no se crea un schema nuevo para esa operación.
- `VERSION` y `packages/api-client-ts/package.json` a `v0.1.0-tracer.50` / `0.1.0-tracer.50`, tras verificar que `-d`, `-q`, `-m` y los tags no tenían `.50`.
- Regenerados Go y TS con `make generate`. `README.md` actualiza la lista de capacidades fuera de la release.

**Compatibilidad:** aditiva. Nuevo archivo `.proto`, nuevo tipo de evento y propiedad opcional de respuesta; `buf breaking` y `oasdiff` en verde. Correcciones de la revisión semántica (sensibilidad, clave compuesta y presencia de rumbo/velocidad) aplicadas sobre la misma rama antes de publicar.

**Aviso al subir el pin del cliente Go (git-workflow §8):** sin renombres de constantes existentes. Se agregan `EnVivo` y `Stale` (`PosicionClienteFrescura`) y `PosicionClienteObjetoUnidad` (prefijada por el tipo `Unidad` del paquete, no por colisión de enums).

**Verificación:** `make lint`, `make verify`, `make check-registro`, `make breaking`, `make breaking-openapi`, `make check-reproducible`, `make check-version-ts` y `make check-ts-exports` en verde. `make contract-tests` queda pendiente: requiere un tag publicado.

**Archivos modificados:** `contracts/events/ai27/eventos/v1/posicion.proto`, `contracts/events/registro.tipos.yaml`, `contracts/events/INVENTARIO.md`, `contracts/openapi/bff.yaml`, `packages/api-client-go/eventos/ai27/eventos/v1/posicion.pb.go`, `packages/api-client-go/bff/bff.gen.go`, `packages/api-client-go/registro/registro.gen.go`, `packages/api-client-ts/src/eventos/ai27/eventos/v1/posicion_pb.ts`, `packages/api-client-ts/src/openapi/bff.gen.ts`, `packages/api-client-ts/src/registro/registro.gen.ts`, `packages/api-client-ts/package.json`, `VERSION`, `README.md` y `CHANGELOG.md`.

## [tracer.50] — documentación de roles (DEC-158)

**Absorbida por `tracer.50` (DEC-159).** Entró a `-d` sin ola propia (PR #177, DEC-158 #3) y se publica con la ola de posición GPS, que le pone encabezado `[tracer.50]`. No cambia forma por sí misma; el cambio de forma de esta ola es el de DEC-159.

**Para quién:** `pf-web-frontend-internal` (qué rol puede qué operación y qué código recibe el resto), `pf-svc-bff` (guarda de rol de `listarGps`).

**Resumen:** cambia SOLO descripciones de `bff.yaml`. Ninguna forma cambia: ni campos, ni tipos, ni enums, ni `required`. Los textos describen el código de `bff` `v0.1.27` y, en `listarGps` y la bandeja, la regla decidida en DEC-158.

**Cambios:**
- `listarGps` (DEC-158 #1): leen `jefe_operativo`, `monitorista`, `supervisor`, `coordinador`, `administrador` y `reaccion`; `cotizacion` y `ejecutivo` reciben `403`. **`bff` `v0.1.27` todavía no aplica esta guarda** (solo exige audiencia Interna); el texto describe la regla decidida y la guarda llega en un cambio aparte del `bff`.
- `reporteViajes` y `reporteEstados` (DEC-152 #5): solo `monitorista`, `supervisor`, `coordinador` y `administrador`; el resto, `403`.
- `listarAdjuntos` y `descargarAdjunto`: misma guarda de monitoreo, con el `404` de alcance que ya documentaban. `operacion.yaml` no cambia: `operacion` `v0.1.24` solo evalúa alcance en estas dos operaciones; el rol lo evalúa el `bff`.
- `listarClientes` (DEC-152 #15): lo leen todos los roles internos, `administrador` incluido; el `bff` no aplica guarda por rol. El Cliente recibe `403`.
- Vehículos y custodios (`listarVehiculos`, `obtenerVehiculo`, `listarCustodios`, `obtenerCustodio`, `crearVehiculo`, `actualizarVehiculo`, `crearCustodio`, `actualizarCustodio`; DEC-152 #3 y #12): el resto de los roles internos recibe `403`. El `bff` evalúa el rol antes de consultar el recurso; el `404` de recurso inexistente solo lo ve quien tiene permiso de lectura o escritura.
- `listarTrabajoBandeja` (DEC-158 #2): un rol interno sin bandeja recibe `404` y no `403`, como excepción explícita de DEC-132 #1. La bandeja se resuelve desde la sesión (DEC-103) y para ese rol no existe.

**Compatibilidad:** sin cambio de forma. Regenerado el cliente TS (`bff.gen.ts`, solo comentarios); el cliente Go no cambia.

**Aviso al subir el pin del cliente Go (git-workflow §8):** sin enums nuevos ni constantes renombradas.

**Archivos modificados:** `contracts/openapi/bff.yaml`, `packages/api-client-ts/src/openapi/bff.gen.ts` y `CHANGELOG.md`.

## 2026-11-30 17:29 [tracer.49] — documentación del contrato: roles por operación de viajes (DEC-152, DEC-157), `segundo_factor` obligatorio y cancelación de Operación (DEC-156, DEC-157)

**Condición cumplida (DEC-157):** `operacion` `v0.1.24` y `bff` `v0.1.27` están en `-m` y tagueados. La ola `tracer.49` no se había tagueado, así que la corrección entra en la misma ola, sin subir `VERSION`.

**Para quién:** `pf-web-frontend-internal` y `pf-web-frontend-client` (qué rol puede qué operación, qué código recibe cada uno, cómo pedir el segundo factor), `pf-svc-bff`, `pf-svc-operacion` e `pf-svc-identidad`.

**Resumen:** ola aditiva que SOLO cambia descripciones de `bff.yaml`, `operacion.yaml` e `identidad.yaml` y un valor de texto de `viaje.estados.yaml` que ningún generador ni servicio lee. Ninguna forma cambia: ni campos, ni tipos, ni enums, ni `required`. Los textos de roles describen el código publicado: `operacion` `v0.1.24` y `bff` `v0.1.27`.

**Cambios:**
- Roles por operación de viajes (DEC-152, DEC-149): `transicionarViaje`, `fijarEta`, `asignarRecursos`, `guardarFicha`, `obtenerFicha`, `registrarEntradaBitacora`, `listarBitacora`, `abrirEstadia`, `cerrarEstadia`, `listarEstadias`, `abrirIncidencia`, `listarIncidencias` y `resolverIncidencia` en `operacion.yaml` y en `bff.yaml`, más `descargarViaje` en `bff.yaml`. Cada una dice qué roles pueden y qué código reciben los demás: `403` por rol sin la acción, `404` por viaje fuera del alcance de `monitorista`, `supervisor` y `coordinador`. En el `bff`, el Cliente recibe `403` antes de reenviar; en `operacion`, `obtenerFicha` y `listarIncidencias` le responden `404`. Los textos del `bff` y de `operacion` difieren donde el código difiere.
- `asignarRecursos` y `reasignarRecursos` (DEC-157 #1): solo `jefe_operativo` y `administrador`; los demás roles internos reciben `403` y un viaje fuera de alcance, `404` (`operacion` evalúa primero el alcance y después el rol). Sustituye el texto anterior, que decía que `operacion` no aplicaba guarda de rol. `reasignarRecursos` se documenta por primera vez (`operacion.yaml`; el `bff` no la expone).
- `descargarViaje` (DEC-157 #2): solo `monitorista`, `supervisor`, `coordinador` y `administrador`; `jefe_operativo`, `ejecutivo`, `reaccion` y `cotizacion` reciben `403`, el Cliente como antes. El `bff` evalúa el rol antes que el alcance que resuelve `operacion`.
- Orden de los códigos: en `resolverIncidencia` y en el cierre de `transicionarViaje`, el `403` de rol llega después del `404` de alcance (un `monitorista` en un viaje ajeno recibe `404`).
- `emitirSesion` (`identidad.yaml`): deja de decir que la credencial se verifica en Cognito; `identidad` `v0.1.10` usa Keycloak (DEC-071). Quedan otras menciones de Cognito en el archivo (seguridad, credenciales) que no se tocaron.
- `segundo_factor` obligatorio (DEC-156 #8): `iniciarSesion` (`bff`) y `emitirSesion` (`identidad`) describen que el segundo factor es obligatorio para todo usuario (E4-HU-017, DEC-071) y que sin él la respuesta es `401`. El campo NO entra a `required`. El portal lo pide en una segunda pantalla, pero el envío es uno solo (DT-29).
- Cancelación en nombre del cliente (DEC-156 #1 a #3): en `contracts/estados/viaje.estados.yaml`, las aristas `APROBADO`, `ASIGNADO` y `APTO_PARA_SALIDA` → `CANCELADO_POR_CLIENTE` pasan de `disparador: cliente` a `disparador: cliente_u_operacion`, y se agrega DEC-156 a `authority`. `transicionarViaje` (`bff` y `operacion`) documenta quién cancela (el `cliente` y, en su nombre, `jefe_operativo` y `administrador`; `monitorista`, `supervisor`, `coordinador` y los demás internos reciben `403`), el motivo (`causa`) obligatorio para Operación (`400` sin él) y la penalización según el origen del viaje. Si Supervisor y Coordinador cancelarán sigue pendiente en DEC-156; el texto dice lo que hace hoy el backend. Cancelar un viaje `ASIGNADO` o `APTO_PARA_SALIDA` libera la reserva de la escolta (DEC-157 #3) y la historia de transiciones guarda al actor (DEC-157 #4); esa historia no aparece en ninguna respuesta del contrato.
- `VERSION` y `packages/api-client-ts/package.json` a `0.1.0-tracer.49`. Regenerados los clientes Go y TS: solo cambian comentarios. Los tipos de estados Go y TS no cambian ni un byte. `info.version` de los YAML no se toca, igual que en las olas anteriores.

**Compatibilidad:** sin cambio de forma. `disparador` se lee como un solo texto y ni `gen-estados` ni `operacion` lo consumen (los tipos generados no lo incluyen); una lista habría roto el parseo del generador, por eso se eligió un valor escalar nuevo.

**Aviso al subir el pin del cliente Go (git-workflow §8):** sin enums nuevos ni constantes renombradas.

**Archivos modificados:** `contracts/estados/viaje.estados.yaml`, `contracts/openapi/{bff,operacion,identidad}.yaml`, `packages/api-client-go/bff/bff.gen.go`, `packages/api-client-ts/src/openapi/{bff,operacion,identidad}.gen.ts`, `VERSION`, `packages/api-client-ts/package.json` y `CHANGELOG.md`.

## 2026-11-25 13:39 [tracer.48] — documentación del contrato: roles por operación (DEC-152)

**Condición cumplida (DEC-148 #78):** `bff` `v0.1.26`, `operacion` `v0.1.23` y `mensajeria` `v0.1.12` están en `-m` y tagueados. Ola lista para revisión; el merge y los dos tags de este contrato los hace el Lead.

**Para quién:** `pf-web-frontend-internal` (qué rol puede qué operación), `pf-svc-bff`, `pf-svc-operacion` y `pf-svc-mensajeria` (guardas verificadas en sus ramas `-d`).

**Resumen:** ola aditiva que SOLO cambia descripciones de `operacion.yaml`, `bff.yaml` y `mensajeria.yaml`. Ninguna forma cambia: ni campos, ni tipos, ni enums, ni `required`. Los textos describen lo decidido en DEC-152 y lo verificado en `-d`.

**Cambios:**
- Roles por operación (DEC-152): `listarClientes` admite audiencia Interna; `listarViajes`, `obtenerViaje`, `obtenerViajeInterno` y `obtenerAsignacion` excluyen `cotizacion`; `resolverIncidencia` la resuelven `supervisor`, `coordinador` y `administrador`; la bandeja implícita de trabajo y `activarEmergencia`/`activarEmergenciaInterno` incluyen `administrador`; `completarFechaHora` solo `jefe_operativo` y `administrador`; `crearIntencionSubidaAdjunto` para `monitorista`, `supervisor`, `coordinador` y `administrador`.
- `listarClientes` del BFF es de audiencia Interna: comparte el listado de todos los clientes activos entre el selector de viajes y los nombres de la bandeja (DEC-118 #1, DEC-152 #15). No promete filtro por alcance ni limita el endpoint a dos roles. No cambia la autorización de escritura del viaje.
- El Coordinador lee y escribe vehículos y custodios; el Jefe Operativo solo lee (DEC-152 #3 y #12). En los chats de viaje visibles, el Administrador lee aunque haya reclamo ajeno y puede reclamar, enviar y liberar únicamente su reclamo propio (DEC-152 #11); no se le habilitan la bandeja por ID, transferencia, atendida ni recibos. `completarFechaHora` exige una fecha posterior al momento de guardar (DEC-152 #14).
- `VERSION` y `packages/api-client-ts/package.json` a `0.1.0-tracer.48`. Regenerados los clientes TS (solo cambian comentarios; los Go no cambian). `info.version` de los YAML no se toca, igual que en las olas anteriores.

**Compatibilidad:** sin cambio de forma.

**Aviso de entrega:** las guardas ya están en `-m` y tagueadas. Al publicar este contrato, actualizar los pines de `core`.

**Aviso al subir el pin del cliente Go (git-workflow §8):** sin enums nuevos ni constantes renombradas.

**Archivos modificados:** `contracts/openapi/{bff,operacion,mensajeria}.yaml`, `packages/api-client-ts/src/openapi/{bff,operacion,mensajeria}.gen.ts`, `VERSION`, `packages/api-client-ts/package.json` y `CHANGELOG.md`.

## 2026-11-24 [tracer.47] — documentación del contrato: fecha pasada, pago tardío, `null` oculto, moneda y destino de transferencia (DEC-148 #62 a #77)

**Para quién:** `pf-web-frontend-internal` y `pf-web-frontend-client` (qué significa cada respuesta), `pf-svc-bff`, `pf-svc-operacion` y `pf-svc-mensajeria` (el texto del contrato describe lo que el backend ya hace).

**Resumen:** ola aditiva que SOLO cambia descripciones de `operacion.yaml`, `bff.yaml` y `mensajeria.yaml`. Ninguna forma cambia: ni campos, ni tipos, ni enums, ni `required`. Los textos se verificaron contra `pf-svc-operacion` `v0.1.22`.

**Cambios:**
- Fecha del servicio en el pasado (DEC-148 #66, #68): crear solicitud con fecha, cotizar y reprogramar responden `400` sin `codigo` propio; aprobar responde `409` con `codigo` `fecha_hora_servicio_pasada`, que se agrega a la lista de códigos del `409` de `aprobarSolicitud`. La regla es "posterior al instante actual", medido en `America/Mexico_City`.
- Pago tardío (DEC-148 #64): `confirmarPago` documenta que un segundo `VENCIDA → PAGADO` responde `409` con `codigo` `transicion_no_permitida`.
- `null` es "oculto" (DEC-148 #67, #73): `Solicitud.cotizacion` y `Solicitud.pago` ya no dicen "null mientras no se ha cotizado". Para `jefe_operativo` siempre llegan `null` y significa oculto. En `HistoricoSolicitudItem`, ese rol no recibe el objeto `cotizacion` ni el `motivo` de `pago_revertido`; el `motivo` de `reprogramada` sí.
- Moneda y monto (DEC-148 #62): la moneda aceptada es solo `MXN` (`operacion` responde `400` con otra); el campo sigue siendo `string`, no enum. Se quita lo de "catálogo pendiente". El monto admite cero y rechaza negativos.
- Destino de la transferencia (DEC-148 #74, DT-28): `TransferenciaEntrada.responsable_destino_id` pasa a significar el id del sujeto en `identidad` (`UsuarioAdmin.id`) SOLO en `transferirConversacion` con `tipo=solicitud` (E10-HU-038): `mensajeria` lo traduce a `idp_subject` y valida el rol `cotizacion` en la misma transacción. En `tipo=viaje` sigue siendo el `sub` del token, sin traducción ni validar su rol, con un solo rechazo: si el valor resuelve como id de sujeto y no como `sub` conocido, `409` con `codigo` `destino_invalido_en_viaje` (DEC-148 #76; pf-svc-mensajeria #72; el `administrador` recibe `403` antes). En `transferirEmergencia` y `transferirEmergenciaPorId` sigue siendo el `sub`, sin traducción ni validar su rol, con el mismo único rechazo: `409` `destino_invalido_en_viaje` (DEC-148 #77; pf-svc-mensajeria #73), que corre tras verificar el reclamo vigente, la versión y que el actor sea el responsable o tenga mando, y antes de escribir; la traducción del id del sujeto en `tipo=viaje` y en las emergencias sigue pendiente (DT-28). `Reclamo.responsable_id` sigue siendo el `sub`; el nombre del responsable no se puede resolver con el contrato actual (hueco de DT-28, sin campos nuevos).
- `VERSION` y `packages/api-client-ts/package.json` a `0.1.0-tracer.47`. Regenerados los clientes Go y TS (solo cambian comentarios). `info.version` de los YAML no se toca, igual que en las olas anteriores.

**Compatibilidad:** sin cambio de forma. `responsable_destino_id` cambia de significado en `tipo=solicitud` sin cambio de forma; ningún frontend lo usa todavía (DEC-148 #74).

**Aviso al subir el pin del cliente Go (git-workflow §8):** sin enums nuevos ni constantes renombradas.

## 2026-11-20 [tracer.46] — `idp_subject` en los eventos de rol y de ciclo de vida del sujeto (DEC-148 #59)

**Para quién:** `pf-svc-identidad` (llenar `idp_subject` al publicar) y `pf-svc-mensajeria` (resolver el `sub` del token con él; la transferencia de conversación #68 no se habilita hasta publicar esta ola).

**Resumen:** ola aditiva. `rol.asignado`, `rol.revocado`, `sujeto.desactivado` y `sujeto.reactivado` llevan el `idp_subject` del sujeto, igual al `sub` de su token (DEC-072), como ya lo hace `alcance.cambiado` desde `tracer.42`.

**Cambios:**
- `contracts/events/ai27/eventos/v1/sujeto.proto`: `idp_subject = 4` en `SujetoDesactivado` y `SujetoReactivado`; `idp_subject = 5` en `RolAsignado` y `RolRevocado`. Números nuevos, sin renumerar.
- `contracts/events/INVENTARIO.md`: nota de la ola.
- `VERSION` y `packages/api-client-ts/package.json` a `0.1.0-tracer.46`. Regenerados los clientes Go y TS.

**Compatibilidad:** campo nuevo; un consumidor en el pin anterior ignora el campo. Un evento publicado antes de la ola llega con `idp_subject` vacío. No hay OpenAPI afectado. `sujeto.creado` no cambia.

**Aviso al subir el pin del cliente Go (git-workflow §8):** sin enums nuevos ni constantes renombradas.

## 2026-11-20 [tooling] — el breaking check del release compara contra la release anterior, no contra `tag^`

**Para quién:** quien promueve y taguea olas. No cambia ningún contrato ni genera artefactos: `VERSION` no sube.

**Resumen:** al empujar el tag de `tracer.45`, el job `verificar` falló en `breaking-openapi` y `publicar` se saltó (sin Release ni paquete npm). Con el tag ya creado, `scripts/breaking-openapi.sh` usaba como línea base el commit anterior al tag (`tag^`). En `pf-contracts-m` ese commit era el `tracer.45` **sin corregir** de la promoción anterior, así que el release comparaba dos borradores de la misma versión y marcaba como ruptura `HistoricoSolicitudItem.de_estado` y `a_estado` (de `string` a `EstadoSolicitud`).

**Cambios:**
- `scripts/breaking-openapi.sh`: la línea base es la última release anterior a `VERSION`: se excluye el tag de la propia versión. En un PR no cambia nada (el tag de `VERSION` aún no existe). En el job del tag compara contra la release previa, igual que en los PR, con la misma allowlist.

**Verificado:** sobre el árbol de `c4f3c4f` con los tags `tracer.44` y `tracer.45` presentes y `VERSION=tracer.45`: el script anterior reproduce el fallo del release (2 rupturas no declaradas por servicio); el nuevo compara contra `v0.1.0-tracer.44` y pasa con las 8 rupturas declaradas de `tracer.45`.

## 2026-11-20 [tooling] — el chequeo de eventos compara contra `pf-contracts-m` y no contra `HEAD`

**Para quién:** quien revisa PR de contratos y quien promueve olas. No cambia ningún contrato ni genera artefactos: `VERSION` no sube.

**Resumen:** `buf` no resuelve `FETCH_HEAD` y lo trata como `HEAD`. `.git#ref=FETCH_HEAD`, la invocación del workflow y de `scripts/breaking-eventos.sh`, comparaba el commit contra sí mismo, así que el `buf breaking` de eventos nunca detectó nada en CI. Medido: contra `ref=FETCH_HEAD` y contra `ref=HEAD` la salida era idéntica; contra el SHA real de `-m` funcionaba y, en un control, detectaba un campo eliminado de un evento.

**Cambios:**
- `scripts/breaking-eventos.sh`: resuelve `#ref=<ref>` a un SHA antes de llamar a `buf`, y falla si no puede resolverlo (antes se habría comparado contra otra cosa).
- `scripts/test-breaking-gate.sh`: caso 9, regresión. En un clon temporal fija `FETCH_HEAD` en la base, commitea un evento con un campo eliminado y exige que el chequeo falle; exige también que un ref sin resolver falle. Se comprobó que el caso falla con el script viejo y pasa con el nuevo.
- `rompimientos/v0.1.0-tracer.45.yaml`: con el chequeo comparando de verdad, `solicitud.estado_cambiado` (que perdió `marca_penalizacion` en la revisión de `tracer.45`, PR #153) aparece como ruptura contra `-m`, que aún trae la versión previa. Se declaran las 5 rupturas: `tracer.45` no está publicado y ningún consumidor pudo fijarlo. Dejan de existir al publicarse `tracer.45`.

**Verificado:** `make test-breaking-gate` (pasa con el arreglo; el caso 9 falla con el script anterior), y `./scripts/breaking-eventos.sh '.git#ref=FETCH_HEAD'` contra el `-m` real: 5 rupturas, todas declaradas.

## 2026-11-19 [tracer.45] — la solicitud entra al contrato y sale del viaje (ADR 38 y 39, DEC-148) — INCOMPATIBLE

**Para quién:** `pf-svc-operacion` (módulo `solicitudes`, enum del viaje), `pf-svc-bff`, `pf-svc-mensajeria` (conversación de la solicitud), `pf-svc-identidad` (rol `cotizacion`), `pf-svc-reportes`, `pf-svc-core` (pins) y los dos frontends. **Cada uno adapta su código en su propio PR al subir el pin.**

**Resumen:** ola **incompatible**, intencional. La `solicitud` pasa a tener API, eventos y rol propios, y el enum de estados del viaje pierde las etapas previas a la aprobación. Es una sola ola porque el enum del viaje, `POST /api/v1/viajes` y la API de solicitudes deben cambiar juntos: si no, el contrato diría "el cliente crea un viaje en `SOLICITADO`" con un estado que ya no existe. No hay datos de producción de V1 que migrar (DEC-148 #7).

**Lo que rompe:**
- `EstadoViaje` (enum de `contracts/estados/viaje.estados.yaml`, `operacion.yaml` y los tipos generados) pierde `SOLICITADO`, `RECHAZADO_POR_AI27` y `RECHAZADO_POR_CLIENTE`, y `CANCELADO` pasa a `CANCELADO_POR_CLIENTE`. `APROBADO` es el único estado inicial.
- Por eso `listarViajes` (filtro `estado`) y `transicionarViaje` (`a_estado`) dejan de aceptar esos valores. Oasdiff lo reporta como ruptura y está declarado en `rompimientos/v0.1.0-tracer.45.yaml`.
- El cliente ya no llama `crearViaje`: ahora crea una solicitud. Solo Operación crea viajes (DEC-026). El viaje nace al aprobar la solicitud, con el mismo id.
- `transicionarViajeCliente` (bff) solo acepta `CANCELADO_POR_CLIENTE`; el cliente ya no rechaza la escolta asignada (DEC-148 #14).
- `Viaje.cancelacion_con_penalizacion` (operacion) y `ViajeSeguimiento.cancelacion_con_penalizacion` (bff): dicen si cancelar el viaje lleva marca de penalización (nació de una solicitud pagada) o ya la lleva. Sin él, el portal no podía mostrar el aviso del 50% ni su confirmación (E1-HU-002).

**Qué se agrega:**
- **API de solicitudes** (`operacion.yaml` y su espejo en `bff.yaml`): `crearSolicitud`, `listarSolicitudes`, `obtenerSolicitud`, `listarHistoricoSolicitud`, `cotizarSolicitud`, `reprogramarSolicitud`, `rechazarCotizacion`, `cancelarSolicitud`, `confirmarPago`, `revertirPago`, `aprobarSolicitud`, `rechazarSolicitud`. Una acción por endpoint porque cada una lleva datos propios.
- **Conversación de la solicitud** (`mensajeria.yaml` y `bff.yaml`): `obtenerConversacionDeSolicitud`, `listarTrabajoMiBandejaSolicitudes` (pool de `cotizacion`), y en el `bff` `obtenerConversacionSolicitud`, `listarMensajesSolicitud`, `enviarMensajeSolicitud` y `listarTrabajoBandejaSolicitudes`. `Conversacion.tipo` (en `mensajeria` y en `bff`) distingue `viaje` de `solicitud`; las dos comparten `viaje_id` porque el viaje hereda el id de la solicitud. Las operaciones por `{id}` (leer, mensajes, enviar, reclamar, liberar, transferir, atendida, recibos) declaran su audiencia por tipo: en `solicitud`, `cotizacion` y `administrador`; el `ejecutivo`, `supervisor`, `coordinador`, `jefe_operativo`, `monitorista` y `reaccion` reciben `403`. Las bandejas de chat solo devuelven `tipo=viaje`, y `obtenerConversacionDeViaje` solo la de `tipo=viaje`. Transferir en una conversación de solicitud a quien no tiene el rol `cotizacion` responde `409 destino_no_es_cotizacion`. `Conversacion.sin_respuesta` expresa la marca de mensaje sin respuesta (DEC-148 #54).
- **Rol `cotizacion`** (noveno rol, interno y global, DEC-148 #1).
- **Eventos** `solicitud.creada` y `solicitud.estado_cambiado` (`solicitud.proto`, registro, inventario). Sin datos comerciales ni de pago en el payload, tampoco la marca de penalización: la superficie amplia lleva metadatos no sensibles (DEC-148 #28).
- **Enum `EstadoSolicitud`** en `operacion.yaml`, verificado contra `solicitud.estados.yaml` por `make check-estados`.

**Reglas:**
- El viaje se crea en la misma transacción que aprueba la solicitud (DEC-148 #52, ADR 39). `aprobarSolicitud` devuelve la solicitud; el viaje se consulta con `obtenerViaje` usando el mismo id.
- Los avisos son marcas dentro de Argos (`Solicitud.avisos`), derivadas del estado y la hora (DEC-148 #53 a #57). Ya no hay aviso por pago confirmado ni por aprobación.
- Fuera de alcance responde `404`; `403` es para la acción que el rol no tiene.

**Aviso al subir el pin del cliente Go (git-workflow §8):**
- Las constantes del viaje en `operacion` conservan sus nombres (`APROBADO`, `ASIGNADO`, ...), **salvo** que desaparecen `SOLICITADO`, `RECHAZADOPORAI27` y `RECHAZADOPORCLIENTE`, y `CANCELADO` pasa a `CANCELADOPORCLIENTE`. Las constantes de `EstadoSolicitud` llevan nombres propios (`SolicitudAprobado`, ...) con `x-enum-varnames`; sin eso el generador habría prefijado **todas** las del viaje por compartir valores.
- En el paquete `estados`: se retiran `EstadoSolicitado`, `EstadoRechazadoPorAi27` y `EstadoRechazadoPorCliente`, y `EstadoCancelado` pasa a `EstadoCanceladoPorCliente`. En TypeScript, las mismas claves de `EstadoViaje`.
- `roles.Todos` pasa de 8 a 9 elementos (`cotizacion`); quien enumere roles lo ve.
- El valor en el cable de los estados que se conservan no cambia.

**Supuestos a confirmar** (DEC-148 no los fija; el contrato los declara así y se pueden ajustar antes de tagear):
- `motivo` es **opcional** al rechazar la cotización y al cancelar la solicitud (`AccionClienteEntrada`); DEC-111 lo exige para el viaje.
- `Monto` es un decimal en texto sin signo; los límites (cero, decimales) y el catálogo de `moneda` siguen pendientes.
- `listarHistoricoSolicitud` lo ven `cotizacion`, `jefe_operativo` (en `PAGADO`) y `administrador`.
- La reversa de un pago es `POST .../reversa-pago` (no `DELETE`) porque necesita un cuerpo con el motivo.
- `jefe_operativo` recibe la `Solicitud` completa, con monto, moneda, notas y la referencia del pago, porque ninguna HU lo acota. DEC-148 #28 trata la cotización como confidencial frente al `ejecutivo`, no frente al Jefe; si el Lead quiere ocultárselo hace falta una vista sin esos campos.
- `CrearSolicitudEntrada` no trae el operador (nombre, teléfono) que menciona E1-HU-001. Es un hueco heredado: `CrearViajeEntrada` tampoco lo tenía. Se completa en la ficha técnica.
- `Conversacion.sin_respuesta` es un booleano y no una marca derivada de `atendida_en`, porque `atendida_en` no distingue "mensaje del cliente sin respuesta".
- Qué pasa al revertir un pago con la vigencia ya terminada, y si `VENCIDA → PAGADO` puede repetirse, siguen pendientes (ADR 38).

**Cambios:**
- `contracts/estados/viaje.estados.yaml`: enum y transiciones enmendados; los estados retirados quedan en `removed`.
- `contracts/openapi/operacion.yaml`, `bff.yaml`, `mensajeria.yaml`, `reportes.yaml`, `_comunes.yaml`: rutas, esquemas, rol y descripciones.
- `contracts/events/`: `solicitud.proto`, `registro.tipos.yaml`, `INVENTARIO.md`; comentario de `viaje.proto`.
- `tools/check-estados` y `Makefile`: el chequeo cubre `EstadoSolicitud`.
- `scripts/contract-tests.sh`: mapa de estados del viaje, mapa de la solicitud y nueve roles.
- `rompimientos/v0.1.0-tracer.45.yaml`: allowlist de las 8 rupturas de OpenAPI, una por valor de enum retirado y operación.
- `tools/breaking-gate`: ahora compara también la línea de detalle de oasdiff, no solo `in API <ruta>`. Antes una entrada autorizaba cualquier ruptura de esa ruta: se comprobó que una ruptura nueva en `GET /api/v1/viajes/{id}` pasaba con la allowlist de esta ola. `scripts/test-breaking-gate.sh` suma tres casos (declarada pasa; otra ruptura en la misma ruta falla; otro valor del mismo filtro falla).
- `VERSION` y `packages/api-client-ts/package.json`: `tracer.45`.
- `packages/api-client-go` y `packages/api-client-ts`: regenerados con `make generate`.

**Verificado:** `make generate`, `check-reproducible`, `lint-openapi`, `check-estados`, `check-registro`, `buf lint`, `buf breaking` contra el SHA de `-m` (compatible; ver nota), `breaking-openapi` con la allowlist, `test-breaking-gate`, `verify`, `check-version-ts`, `check-ts-exports`, `tsc --noEmit`, y el `main.go` del consumidor limpio de `contract-tests.sh` ejecutado contra el árbol local (el job real corre con el tag publicado).

**Nota sobre `buf breaking`:** `buf` no resuelve `FETCH_HEAD` y lo trata como `HEAD`, así que `.git#ref=FETCH_HEAD` (la invocación del workflow y de `scripts/breaking-eventos.sh`) compara el commit contra sí mismo y no detecta nada. Medido: contra `ref=FETCH_HEAD` y contra `ref=HEAD` la salida es idéntica; contra el SHA real de `-m` el chequeo funciona y, en un control, detecta el campo eliminado de un evento. Esta ola se verificó con el SHA. El arreglo del workflow va en un PR aparte.

## 2026-11-19 [tracer.44] — máquina de estados de la solicitud como dato (ADR 38, DEC-148)

**Para quién:** `pf-svc-operacion` (módulo `solicitudes`), `pf-svc-bff`, `pf-svc-reportes`, `pf-svc-mensajeria` y los dos frontends, que reconocerán los estados de la solicitud desde estos tipos. No hay nada que cambiar todavía en los consumidores actuales.

**Resumen:** ola aditiva. Agrega `contracts/estados/solicitud.estados.yaml` y sus tipos Go y TypeScript: 8 estados, 11 transiciones y las funciones para consultarlas. **No modifica el enum del viaje ni ningún OpenAPI.** La enmienda del viaje (salen `SOLICITADO`, `RECHAZADO_POR_AI27` y `RECHAZADO_POR_CLIENTE`; `CANCELADO` pasa a `CANCELADO_POR_CLIENTE`) es incompatible y toca `operacion.yaml`, así que va en una ola aparte junto con el OpenAPI de solicitudes.

**Reglas:**
- La solicitud tiene estados `SOLICITADO`, `COTIZADO`, `PAGADO`, `APROBADO`, `RECHAZADO_POR_AI27`, `RECHAZADO_POR_CLIENTE`, `CANCELADO_POR_CLIENTE` y `VENCIDA` (ADR 38).
- `VENCIDA` no es terminal: su única salida es `VENCIDA -> PAGADO` (DEC-148 #35). `APROBADO` es terminal para la solicitud: nace el viaje con el mismo id.
- Cuatro tokens se llaman igual que en el viaje (`SOLICITADO`, `APROBADO`, `RECHAZADO_POR_AI27`, `RECHAZADO_POR_CLIENTE`) porque son agregados distintos con enums distintos.

**Aviso al subir el pin del cliente Go (git-workflow §8):** sin cambios para quien ya consume. En Go, las constantes de la solicitud llevan el prefijo del tipo (`EstadoSolicitudAprobado`) y no chocan con las del viaje (`EstadoAprobado`). En TypeScript se exporta como `estadosSolicitud` y como subpath `@ai27-tech/contracts/estados/solicitud`.

**Cambios:**
- `contracts/estados/solicitud.estados.yaml`: fuente nueva.
- `tools/gen-estados`: genera por agregado (`viaje` o `solicitud`) según el campo `aggregate`; la salida del viaje queda idéntica byte a byte.
- `packages/api-client-go/estados/solicitud_estados.gen.go` y `packages/api-client-ts/src/estados/solicitudEstados.gen.ts`: generados.
- `packages/api-client-ts/src/index.ts` y `package.json`: reexport `estadosSolicitud` y subpath `./estados/solicitud`.
- `scripts/contract-tests.sh`: aserciones de la solicitud (incluida `VENCIDA -> PAGADO`).
- `Makefile`, `scripts/generar.sh`, `README.md`, `packages/api-client-go/doc.go`: pasan a incluir la solicitud.
- `VERSION` y `packages/api-client-ts/package.json`: `tracer.44`.

**Verificado:** `make verify`, `make check-version-ts`, `make check-ts-exports`, `tsc --noEmit` del paquete TS, y las aserciones nuevas de `contract-tests.sh` contra el árbol local (el consumidor limpio solo corre con el tag publicado).

## 2026-11-19 [tracer.43] — el usuario lee su propio alcance; `403` y `400` documentados (DEC-149 #21, #23 y #24, B-04)

**Para quién:** `pf-svc-identidad` (implementar `obtenerMiAlcance`), `pf-svc-bff` (reenviarlo), `pf-svc-core` (pins) y el panel interno (distinguir "sin clientes asignados" de "sin viajes", y el estado "sin permiso" de la ficha técnica).

**Resumen:** ola aditiva. Agrega la lectura del propio alcance, sin id, y documenta dos comportamientos que el `bff` ya aplica.

**Reglas:**
- `obtenerMiAlcance` (DEC-149 #24): `GET /api/v1/alcances/propio` en `identidad` y `GET /api/v1/sesion/alcance` en `bff`. `identidad` resuelve al usuario por el `idp_subject` del token (DEC-072), así que el panel no necesita su `sujeto_id`. Devuelve solo `clientes_efectivos_ids`. Lo leen `monitorista`, `supervisor` y `coordinador`; otro rol, `403`. Un sujeto sin clientes efectivos recibe la lista vacía con `200`. La guarda de `obtenerAlcanceSujeto` no cambia.
- `obtenerAsignacion` (DEC-149 #23): `403` a `ejecutivo` y `reaccion`. Ya lo aplica `pf-svc-bff` `v0.1.23`; este es el registro en el contrato.
- `fijarClientesSujeto` (DEC-149 #21): `400` si algún cliente no existe o está desactivado, también uno ya asignado que se desactivó después. La lista guardada lo conserva; para editarla hay que quitarlo del payload. Ya lo aplica el `bff`.

**Aviso al subir el pin del cliente Go (git-workflow §8):** sin enums nuevos ni constantes renombradas.

**Cambios:**
- `contracts/openapi/identidad.yaml`: operación `obtenerMiAlcance` y esquema `MiAlcance`.
- `contracts/openapi/bff.yaml`: operación `obtenerMiAlcance`, esquema `MiAlcance`, respuesta `403` y descripción de `obtenerAsignacion`, y descripción de `fijarClientesSujeto`.
- `VERSION` y `packages/api-client-ts/package.json`: `tracer.43`.
- `packages/api-client-go` y `packages/api-client-ts`: regenerados con `make generate`.

**Verificado:** `make generate`, `lint-openapi`, `breaking-openapi` (compatible con `tracer.42`), `check-version-ts` y `check-ts-exports`.

## 2026-11-17 [tracer.42] — `idp_subject` en el alcance de monitoreo (DEC-149 #21 y #22)

**Para quién:** `pf-svc-identidad` (llenar `idp_subject` en `alcance.cambiado` y `listarAlcances`), `pf-svc-operacion`, `pf-svc-reportes` y `pf-svc-mensajeria` (indexar su proyección de alcance por `idp_subject`) y `pf-svc-bff` (rechazar organizaciones desactivadas en `fijarClientesSujeto`).

**Resumen:** ola aditiva. Corrige un hueco de `tracer.41`: el token solo trae el `sub` opaco del IdP y el `sujeto_id` se resuelve en `identidad` (DEC-072), así que un consumidor no podía encontrar el alcance de quien hace la petición. El alcance ahora viaja con el `idp_subject` del sujeto.

**Reglas:**
- `alcance.cambiado` y `AlcanceEfectivo` (`listarAlcances`) llevan `idp_subject`, igual al `sub` del token del sujeto. Los consumidores indexan su proyección por él (DEC-149 #22).
- Si el `idp_subject` de un sujeto cambia, `identidad` vuelve a publicar su alcance.
- `fijarClientesSujeto` del `bff`: `400` si algún cliente no existe o su organización está desactivada; un cliente ya asignado que se desactiva después se queda en la lista (DEC-149 #21). Solo cambia la descripción.

**Cambios:**
- `contracts/events/ai27/eventos/v1/sujeto.proto`: campo `idp_subject = 4` en `AlcanceCambiado`.
- `contracts/openapi/identidad.yaml`: `AlcanceEfectivo.idp_subject` (obligatorio en la respuesta).
- `contracts/openapi/bff.yaml`: descripción de `fijarClientesSujeto`.
- `VERSION`, `info.version`, `INVENTARIO.md` y `packages/api-client-ts/package.json` a `0.1.0-tracer.42`. Regenerados los clientes Go y TS.

**Aviso al subir el pin del cliente Go (git-workflow §8):** sin enums nuevos ni constantes renombradas.

## 2026-11-13 17:29 [tracer.41] — alcance del monitoreo por cliente: "mis clientes" (DEC-149 #18 a #20, DT-07)

**Para quién:** `pf-svc-identidad` ("mis clientes", clientes efectivos por jerarquía, `alcance.cambiado` y su snapshot), `pf-svc-operacion` (cliente de la unidad como dato del roster, proyección de `alcance.cambiado` y filtro por cliente en los viajes), `pf-svc-reportes` y `pf-svc-mensajeria` (proyección de `alcance.cambiado` y filtro por cliente), `pf-svc-bff` (`fijarClientesSujeto` con validación contra `catalogos`, cliente de la unidad, `cliente` y `unidades` de `ViajeResumen`, `403` de Ejecutivo y Reacción) y el panel interno (`/roster` con "mis clientes" y el cliente de la unidad, bandeja con cliente y unidades).

**Resumen:** ola aditiva. Al Monitorista se le asigna una lista "mis clientes" en `identidad`; ve todos los viajes de esos clientes que pasaron por `APROBADO`. Supervisor y Coordinador ven la unión de los clientes de sus subordinados; `jefe_operativo` y `administrador`, todos. `identidad` publica `alcance.cambiado` con los clientes efectivos del sujeto y ofrece su snapshot (`listarAlcances`); `operacion`, `reportes` y `mensajeria` lo proyectan y filtran por `viaje.cliente_id`, sin cruce con unidades. Cada unidad gana un cliente al que sirve, opcional: dato del roster que no define el alcance. `ViajeResumen` del `bff` gana `cliente` y `unidades`, solo para la audiencia Interno. "Mis unidades" queda deprecada. Se retiran los avisos "el alcance por unidad aún no se aplica (DT-07)".

**Reglas:**
- Alcance (DEC-149 #5, #6 y #18): `cliente_id` del viaje entre los clientes efectivos del sujeto (sus "mis clientes" más los de sus subordinados por la jerarquía de `identidad`), y viaje que pasó por `APROBADO` (nunca `SOLICITADO` ni `RECHAZADO_POR_AI27`). El monitoreo sigue al cliente del viaje, no al de la unidad prestada. El `cliente_id` y el estado `activa` de las unidades no intervienen.
- "Mis clientes" (DEC-149 #18): la fijan `administrador` y `jefe_operativo` con `fijarClientesSujeto`, que reemplaza el conjunto completo (idempotente). `409 rol_sin_alcance` si el sujeto no es `monitorista`. Un cliente puede estar en la lista de varios Monitoristas. Al cambiar de rol se retira (DEC-140 #3). `identidad` no valida los ids contra `catalogos`; el `bff` responde `400` si algún cliente no existe.
- Fuera de alcance, el viaje no aparece en `listarViajes` y toda operación sobre él responde `404`. `403` es para la acción que el rol no tiene (DEC-149 #8). Esto reemplaza el "403 fuera de alcance" que decían adjuntos, descarga del expediente y `obtenerViajeInterno`.
- `ejecutivo` y `reaccion`: `403` en `listarViajes` y en `obtenerViajeInterno` del `bff` (DEC-149 #16). En `operacion.obtenerViaje`, `ejecutivo` recibe `403` y `reaccion` sigue leyendo, porque el `bff` compone con su token el detalle de su caso (`obtenerEmergencia`).
- Cliente de la unidad (DEC-149 #2, #13 y #18): `cliente_id` opcional y nulo, dato del roster para asignar la escolta y reconocer el préstamo. En `modificarUnidad`, ausente = no se toca y `null` lo quita. `400` si el cliente no existe o está inactivo en `catalogos`. La regla `unidad_con_reserva_vigente` (DEC-142 #5) también aplica a `cliente_id`.
- Evento (DEC-149 #20): `alcance.cambiado` lleva el conjunto completo de clientes efectivos (snapshot, idempotente), con orden por `sujeto_id`. `identidad` lo emite para cada sujeto cuyo conjunto cambie: el Monitorista al fijar "mis clientes", y su Supervisor y Coordinador al cambiar los clientes de un subordinado o la jerarquía; al retirar el alcance por cambio de rol, con el conjunto vacío.
- Snapshot `identidad.listarAlcances`: solo para servicio interno, con la forma de `listarSesionesRevocadas` (ADR 26). Solo trae sujetos con conjunto no vacío. Cada item tiene la forma del payload de `alcance.cambiado`.
- `ViajeResumen.cliente` y `ViajeResumen.unidades` (DEC-149 #11, #14): el `bff` los omite para la audiencia Cliente. `unidades` vacío o ausente sin escolta asignada.

**Deprecaciones (DEC-149 #18):** en `identidad.yaml` y su espejo de `bff.yaml`, `fijarUnidadesSujeto` (`PUT /api/v1/sujetos/{id}/alcance/unidades`), `UnidadesSujetoEntrada`, `AlcanceSujeto.unidades_ids` y `AlcanceSujeto.unidades_efectivas_ids` quedan `deprecated: true`. Ya no definen el alcance ni publican `alcance.cambiado`. No se borran ni salen de `required`, para que subir el pin no rompa a los consumidores; se eliminan en una ola posterior.

**Cambios:**
- `contracts/events/ai27/eventos/v1/sujeto.proto`: mensaje `AlcanceCambiado` (`sujeto_id`, `clientes_efectivos_ids`, `cambiado_en`); se quita el comentario que daba el evento de alcance por pendiente.
- `contracts/events/registro.tipos.yaml` e `INVENTARIO.md`: tipo `alcance.cambiado` (`identidad` → `operacion`, `reportes`, `mensajeria`), con su nota de familia.
- `contracts/openapi/identidad.yaml`: `fijarClientesSujeto` (`PUT /api/v1/sujetos/{id}/alcance/clientes`) y schema `ClientesSujetoEntrada`; `AlcanceSujeto.clientes_ids` y `AlcanceSujeto.clientes_efectivos_ids`; `listarAlcances` (`GET /api/v1/alcances`), tag `alcances`, schemas `AlcanceEfectivo` y `PaginaAlcances`; deprecaciones de arriba; descripciones de `obtenerAlcanceSujeto`, `fijarRolSujeto` y del tag `gobierno` (qué operaciones publican `alcance.cambiado`).
- `contracts/openapi/operacion.yaml`: regla de alcance en `info.description`; `cliente_id` en `Unidad`, `UnidadEntrada` y `UnidadModificacion`; descripciones de `listarViajes`, `obtenerViaje`, `crearUnidad`, `modificarUnidad`, adjuntos y descargas. Respuestas `403` agregadas en `listarViajes`, `obtenerViaje`, `obtenerFicha`, `obtenerAsignacion`, `listarBitacora`, `listarIncidencias` y `listarEstadias`; `404` en `transicionarViaje`, `asignarRecursos`, `reasignarRecursos`, `fijarEta`, `registrarEntradaBitacora`, `abrirIncidencia` y `abrirEstadia`.
- `contracts/openapi/bff.yaml`: regla de alcance en `info.description`; `fijarClientesSujeto` y `ClientesSujetoEntrada` (espejo de `identidad`); `AlcanceSujeto` con los campos nuevos y las deprecaciones; `cliente_id` en `Unidad`, `UnidadEntrada` y `UnidadModificacion`; `ViajeResumen.cliente` y `ViajeResumen.unidades` con los schemas `ClienteViajeResumen` y `UnidadViajeResumen`; descripciones de `listarViajes`, `obtenerViajeInterno`, `descargarViaje`, `obtenerAlcanceSujeto`, roster, administración, emergencias del monitoreo, dashboard y evidencia. Respuesta `403` en `listarViajes`; `404` en `transicionarViaje`, `fijarEta` y `listarEmergenciasViaje`.
- `contracts/openapi/reportes.yaml`: descripción del tag `reportes` con el alcance por cliente y la proyección de `alcance.cambiado`. Sin cambio de schemas.
- `contracts/openapi/mensajeria.yaml`: convención de alcance de las emergencias del viaje en `info.description`, con la proyección de `alcance.cambiado`; descripciones de `listarEmergencias`, `activarEmergencia`, `cerrarEmergencia` y `cerrarEmergenciaPorId`. Sin cambio de schemas.
- `info.version` de todas las specs, `VERSION`, `INVENTARIO.md` y `packages/api-client-ts/package.json` a `0.1.0-tracer.41`.
- Regenerados `packages/api-client-go/{identidad,operacion,bff,registro}`, `packages/api-client-go/eventos/.../sujeto.pb.go`, `packages/api-client-ts/src/openapi/{identidad,operacion,bff,mensajeria}.gen.ts`, `packages/api-client-ts/src/eventos/.../sujeto_pb.ts` y `packages/api-client-ts/src/registro/registro.gen.ts`.

**Aviso al subir el pin del cliente Go (git-workflow §8):** sin constantes de enum renombradas: la ola no agrega enums. Los campos y la operación deprecados llevan `// Deprecated:` en el código generado; un consumidor que corra `staticcheck` (SA1019) los verá como aviso. Ojo con `UnidadModificacion.ClienteId` (`*openapi_types.UUID` con `json:"cliente_id"`, sin `omitempty`, igual que `FichaTecnicaEntrada.Tracto`): un consumidor Go que serialice un `UnidadModificacion` sin fijar `ClienteId` manda `"cliente_id": null` y le QUITA el cliente a la unidad. Quien reenvíe el PATCH debe pasar el cuerpo tal cual o construirlo sin ese campo.

**Verificación:** `make generate`, `make verify`, `make check-version-ts`, `make check-reproducible`, `make breaking-openapi` (compatible con `v0.1.0-tracer.40`), `make breaking` y `make contract-tests` en verde.

## 2026-11-09 [tracer.40] — administración de usuarios, alcance de monitoreo y organizaciones (E8-T19, DEC-139/140/141/144/145)

**Para quién:** el panel interno, que necesita `/administracion` (usuarios, roles, alcance y organizaciones) y la tarjeta "mis unidades" de `/roster`. También `pf-svc-identidad` (gobierno de sujetos, alcance, jerarquía y tenants), `pf-svc-catalogos` (alta y edición del expediente del cliente), `pf-svc-bff` (proyección, permisos por rol y orquestación de la organización) y `pf-svc-core` (gobierno de identidad en proceso).

**Resumen:** ola aditiva. En `identidad.yaml`, nueve operaciones nuevas: listado y búsqueda de sujetos, edición del nombre, revocación de sesiones por sujeto con motivo, lectura y edición del alcance y la jerarquía, y tenants de organización. `fijarRolSujeto` y `desactivarSujeto` documentan su `codigo` de 403 y 409. `Sujeto` gana `nombre` e `identificador_usuario`, opcionales. En `catalogos.yaml`, alta idempotente y edición del cliente; `Cliente` gana `correo` y `telefono`, opcionales. En `bff.yaml`, tag nuevo `administracion` con once proyecciones espejo de `identidad` y cuatro operaciones propias de organización. No cambia `revocarSesion`.

**Reglas:**
- Permisos (`bff` e `identidad`): escribe solo `administrador`, salvo `fijarUnidadesSujeto`, que también escribe `jefe_operativo` (DEC-140 #1, DEC-142 #2). El `jefe_operativo` lee `listarSujetos` solo con `rol=monitorista` y `obtenerAlcanceSujeto` solo de Monitoristas. Otro rol, `403`.
- `fijarRolSujeto`: `403` `autoescalamiento`; `409` `rol_igual`, `sujeto_desactivado`, `ultimo_administrador` y `rol_cruza_audiencia` (DEC-141 #1). Al cambiar de rol se retira el alcance del rol anterior (DEC-140 #3).
- `desactivarSujeto`: `409` `ultimo_administrador` (DEC-139 #3). Revocar la sesión viva es parte de la operación: si falla, la desactivación falla (G-6).
- `revocarSesionesSujeto`: `motivo` obligatorio, texto libre; sin él o vacío, `400` (DEC-139 #1). El motivo se queda en la auditoría de `identidad`; no cambia `sesion.revocada`.
- Alcance: `fijarUnidadesSujeto` y `fijarSubordinadosSujeto` reemplazan el conjunto completo (idempotentes). Una unidad puede estar en varios Monitoristas (DEC-145 #1). La jerarquía es exclusiva (DEC-145 #2). `409` `rol_sin_alcance`, `subordinado_rol_invalido` y `subordinado_con_superior`. El `bff` valida contra `operacion` que las unidades existan (`400`).
- Organización (DEC-144 #2): el `bff` escribe `catalogos` (`crearCliente`) e `identidad` (`crearTenant`) con el mismo id; las dos altas son idempotentes por id. Nombre, correo y teléfono obligatorios; el correo debe contener `@` (DEC-139 #2). Desactivar es terminal (DEC-139 #4): `409` `organizacion_desactivada` al dar de alta otra vez ese id o al editarla. El acceso de sus usuarios se corta en el siguiente refresco.
- `es_propio` de `UsuarioAdmin` lo resuelve el `bff` contra el `sub` del token (B-14).
- Alta de usuario en el `bff` sin `tenant_id` (B-7): el panel envía `organizacion_id` solo para `cliente` (obligatorio ahí, prohibido para un rol interno; `400` si no se cumple, `409` `organizacion_desactivada` si está desactivada). El `bff` traduce la organización al tenant del cliente (DEC-112) y resuelve el tenant interno de AI27 para los roles internos con `listarTenants`. El `AltaSujetoEntrada` de `identidad` no cambia.

**Cambios:**
- `contracts/openapi/identidad.yaml`: `listarSujetos` (`GET /api/v1/sujetos`), `editarSujeto` (`PATCH /api/v1/sujetos/{id}`), `revocarSesionesSujeto` (`POST /api/v1/sujetos/{id}/revocaciones`), `obtenerAlcanceSujeto` (`GET /api/v1/sujetos/{id}/alcance`), `fijarUnidadesSujeto` (`PUT .../alcance/unidades`), `fijarSubordinadosSujeto` (`PUT .../alcance/subordinados`), `listarTenants` (`GET /api/v1/tenants`), `crearTenant` (`PUT /api/v1/tenants/{id}`) y `desactivarTenant` (`DELETE /api/v1/tenants/{id}`). Schemas `PaginaSujetos`, `EdicionSujetoEntrada`, `RevocacionSesionesEntrada`, `RevocacionSesionesResultado`, `AlcanceSujeto`, `UnidadesSujetoEntrada`, `SubordinadosSujetoEntrada`, `Tenant`, `TenantEntrada` y `PaginaTenants`. Tag nuevo `tenants`. Descripción de `CredencialesEntrada.segundo_factor`: el MFA es obligatorio en V1 (E4-HU-017, DEC-094); el schema no cambia.
- `contracts/openapi/catalogos.yaml`: `crearCliente` (`PUT /api/v1/clientes/{id}`) y `actualizarCliente` (`PATCH /api/v1/clientes/{id}`); schemas `ClienteEntrada` y `ClienteCambios`; `Cliente.correo` y `Cliente.telefono`.
- `contracts/openapi/bff.yaml`: `listarSujetos`, `altaSujeto`, `obtenerSujeto`, `editarSujeto`, `desactivarSujeto`, `reactivarSujeto`, `fijarRolSujeto`, `revocarSesionesSujeto`, `obtenerAlcanceSujeto`, `fijarUnidadesSujeto` y `fijarSubordinadosSujeto` bajo `/api/v1/sujetos`, con las rutas de `identidad`; `listarOrganizaciones`, `crearOrganizacion`, `actualizarOrganizacion` y `desactivarOrganizacion` bajo `/api/v1/organizaciones`. Schemas `UsuarioAdmin`, `OrganizacionResumen`, `PaginaUsuariosAdmin`, `Organizacion`, `OrganizacionEntrada`, `OrganizacionCambios`, `PaginaOrganizaciones` y los espejos de entrada y alcance de `identidad`. Misma corrección de texto en `segundo_factor`.
- No se proyecta `listarHistorialSujeto` (nadie lo pidió).
- `info.version`, `VERSION`, `INVENTARIO.md` y `packages/api-client-ts/package.json` a `0.1.0-tracer.40`.
- Regenerados `packages/api-client-go/{identidad,catalogos,bff}` y `packages/api-client-ts/src/openapi/{identidad,catalogos,bff}.gen.ts`.

**Aviso al subir el pin del cliente Go (git-workflow §8):** el valor en el cable no cambia; solo el identificador Go.
- `identidad`: el enum nuevo `TenantTipo` (`interno`, `cliente`) comparte `cliente` con `Rol`, así que las ocho constantes de `Rol` se prefijan: `Administrador`, `Cliente`, `Coordinador`, `Ejecutivo`, `JefeOperativo`, `Monitorista`, `Reaccion` y `Supervisor` pasan a `RolAdministrador`, `RolCliente`, etc. Hoy ningún consumidor (`bff`, `core`, `identidad`) usa las constantes cortas.
- `catalogos`: con `ClienteCambiosEstado`, `Activo` e `Inactivo` (de `ValorCatalogoEntradaEstado`) pasan a `ValorCatalogoEntradaEstadoActivo` y `ValorCatalogoEntradaEstadoInactivo`. Las usan las pruebas de integración de `pf-svc-catalogos` (`internal/tipos/tipos_integracion_test.go`, `consultas_integration_test.go`).
- `bff`: sin constantes renombradas.

**Verificación:** `make generate`, `make verify`, `make check-version-ts`, `make check-reproducible`, `make breaking-openapi` (compatible con `v0.1.0-tracer.39`) y `make contract-tests` en verde.

## 2026-11-09 [tracer.39] — `/roster` del Jefe Operativo y vehículos y custodios de `/catalogos` en el `bff` (E8-T21, DEC-142)

**Para quién:** el panel interno, que necesita armar el roster (alta y edición de unidades) en `/roster` y dar de alta vehículos y custodios en `/catalogos` (adelanto de E8-T16). También `pf-svc-operacion`, que implementa las reglas del roster, y `pf-svc-bff`, que reenvía. Hoy las unidades se siembran por SQL.

**Resumen:** ola aditiva. En `operacion.yaml`, `crearUnidad` y `modificarUnidad` declaran `409` con su `codigo` y documentan sus `400` y `403`; la "PREGUNTA ABIERTA (Operación)" sobre exclusividad se reemplaza por la regla decidida. En `bff.yaml`, once proyecciones espejo nuevas, solo audiencia Interno, con los mismos `operationId` de `operacion` y `catalogos`. No cambia la forma de `Unidad`, `UnidadEntrada` ni `UnidadModificacion`.

**Escolta del viaje para la ficha técnica (E8-T12):** `obtenerAsignacion` (`GET /api/v1/viajes/{id}/asignacion`) se proyecta al `bff` con cada unidad legible (`vehiculo` y `custodios`, como `listarUnidades`). Cualquier rol interno la lee; el Cliente recibe `404`. La ficha deja de pedir el roster completo con `listarUnidades` (que responde `403` al monitorista) y muestra la escolta de su viaje. Schema nuevo `EscoltaVigente` en el bff, espejo del de `operacion` con `Unidad` legible.

**La flota es de AI27 (DEC-143):** `VehiculoEntrada` del `bff` no lleva `cliente_id`. En `catalogos.yaml`, `cliente_id` deja de ser obligatorio en `VehiculoEntrada` y queda obsoleto: si llega se acepta y se ignora (cambio compatible: solo relaja la entrada).

**Reglas (DEC-142):**
- Unidades (`crearUnidad`, `obtenerUnidad`, `modificarUnidad`): entran `jefe_operativo` y `administrador`; otro rol, `403` (#3).
- Exclusividad: un vehículo y un custodio están en una sola unidad activa a la vez; en una desactivada se pueden reusar. `409` `vehiculo_en_otra_unidad` o `custodio_en_otra_unidad`, también al reactivar (#4).
- Reserva: una unidad con reserva en un viaje no terminal no se edita ni se desactiva. `409` `unidad_con_reserva_vigente`, solo en `modificarUnidad` (#5).
- `400`: vehículo o custodio inexistente o inactivo, custodios repetidos, o cantidad fuera de regla por tipo (patrulla 1 o 2, moto 1).
- Vehículos y custodios: leen (`listar*`, `obtener*`) `jefe_operativo` y `administrador`; escribe (`crear*`, `actualizar*`) solo `administrador` (#6). `catalogos` no revisa rol, así que la guarda la aplica el `bff`.

**Cambios:**
- `contracts/openapi/operacion.yaml`: `409` en `crearUnidad` y `modificarUnidad`; `403` en `obtenerUnidad`; descripciones con roles, `400` y `codigo`; comentario de exclusividad en el schema `Unidad`.
- `contracts/openapi/bff.yaml`: `obtenerAsignacion` (`GET /api/v1/viajes/{id}/asignacion`) y schema `EscoltaVigente`; `crearUnidad` (`POST /api/v1/unidades`), `obtenerUnidad` y `modificarUnidad` (`GET` y `PATCH /api/v1/unidades/{id}`), que responden la `Unidad` legible de tracer.38; `listarVehiculos`, `crearVehiculo`, `obtenerVehiculo`, `actualizarVehiculo`, `listarCustodios`, `crearCustodio`, `obtenerCustodio`, `actualizarCustodio` bajo `/api/v1/vehiculos` y `/api/v1/custodios`. Schemas espejo `UnidadEntrada`, `UnidadModificacion`, `Vehiculo`, `VehiculoEntrada`, `VehiculoCambios`, `PaginaVehiculos`, `Custodio`, `CustodioEntrada`, `CustodioCambios`, `PaginaCustodios`. Tags `roster` y `recursos`.
- Las listas proyectan solo `cursor`. No se proyectan `ids` (lectura por lote, mismo criterio que `listarClientes`) ni `a_fecha` (lectura probatoria); agregarlos después es aditivo. `catalogos` no filtra por estado: las listas traen activos e inactivos.
- `info.version`, `VERSION`, `INVENTARIO.md` y `packages/api-client-ts/package.json` a `0.1.0-tracer.39`.
- Regenerados `packages/api-client-go/{bff,operacion}` y `packages/api-client-ts/src/openapi/{bff,operacion}.gen.ts`.

**Aviso al subir el pin del cliente Go del `bff` (git-workflow §8):** los enums nuevos comparten valores con enums que ya existían, así que el generador prefija constantes viejas. Cambian `Custodio` y `Vehiculo` (de `AptitudRecursoRecurso`) a `AptitudRecursoRecursoCustodio` y `AptitudRecursoRecursoVehiculo`; `Activo` e `Inactivo` (de `ClienteEstado`) a `ClienteEstadoActivo` y `ClienteEstadoInactivo`; `Moto` y `Patrulla` (de `UnidadTipo`) a `UnidadTipoMoto` y `UnidadTipoPatrulla`. `bffclient.Vehiculo` y `bffclient.Custodio` pasan a ser los tipos nuevos. El valor en el cable no cambia.

**Verificación:** `make generate`, `make verify`, `make check-version-ts`, `make check-reproducible`, `make breaking-openapi` (compatible con `v0.1.0-tracer.38`) y `make contract-tests` en verde.

## 2026-11-06 [tracer.38] — unidad del roster legible en el `bff` (DT-19)

**Para quién:** el panel interno, que en "Asignar escolta" y en el alta de viaje mostraba cada unidad del roster como UUID de vehículo y de custodios. También `pf-svc-bff`, que compone los datos.

**Resumen:** ola aditiva en `bff.yaml`. `Unidad` (respuesta de `listarUnidades`) gana dos campos opcionales y de solo lectura:
- `vehiculo`: `{economico, placas}`, ambos opcionales como en `catalogos`;
- `custodios`: `[{id, nombre}]`, en el orden de `custodios_ids`.

Los arma el `bff` desde `catalogos`, como ya hace con la escolta del detalle de Reacción (DEC-121). Si el vehículo o un custodio ya no existe en el catálogo, el campo o el custodio no aparece y el consumidor muestra el id. No cambia `operacion`.

**Cambios:**
- `contracts/openapi/bff.yaml`: `Unidad.vehiculo` y `Unidad.custodios`, schemas nuevos `VehiculoUnidad` y `CustodioUnidad`.
- `info.version`, `VERSION`, `INVENTARIO.md` y `packages/api-client-ts/package.json` a `0.1.0-tracer.38`.
- Regenerados `packages/api-client-go/bff/bff.gen.go` y `packages/api-client-ts/src/openapi/bff.gen.ts`.

**Verificación:** `make generate`, `make verify`, `make check-version-ts`, `make breaking-openapi` (compatible con `v0.1.0-tracer.37`) y `make contract-tests` en verde.

## 2026-11-04 [tracer.37] — emergencias del monitoreo por viaje en el `bff` (E8-T18, DEC-135)

**Para quién:** `pf-svc-bff` (sirve las tres rutas), `pf-svc-core` (adaptador en proceso) y el panel interno (E8-T18), que necesita activar, anotar y ver los casos de un viaje desde su detalle.

**Resumen:** ola aditiva en `bff.yaml`. Bajo `/api/v1/panel/viajes/{id}/emergencias` el monitoreo lista los casos del viaje (`listarEmergenciasViaje`), activa uno (`activarEmergenciaInterno`) y anota (`agregarNotaEmergenciaInterno`). La lista da el id del caso que piden la nota y `cerrarEmergenciaPorId`. Antes solo existían las rutas del cliente y la bandeja de Reacción, así que un monitorista no tenía de dónde sacar el id de un caso.

**Reglas (DEC-135):**
- Listar: `monitorista`, `supervisor`, `coordinador` y `administrador`. Fila mínima `EmergenciaViaje` (id, estado, activada_en), todos los estados, del más antiguo al más reciente.
- Activar: `monitorista`, `supervisor` y `coordinador` (DEC-045 #9). 201 nuevo, 200 reentrega, 409 `viaje_en_estado_terminal` que aplica el `bff` antes de reenviar.
- Anotar: los mismos cuatro roles que listar; Reacción no escribe (DEC-121 #4). 409 `emergencia_cerrada`.
- Otro rol interno: 403 (DEC-132). Los roles los revisa `mensajeria`; el `bff` no valida rol.

**Escolta del viaje en `operacion` (pregunta 10 de E8-T18):** `obtenerAsignacion` (`GET /api/v1/viajes/{id}/asignacion`) devuelve `EscoltaVigente`: las unidades de la asignación vigente, cada una como `Unidad` del roster (`tipo`, `vehiculo_id`, `custodios_ids`). Sin asignación vigente, `unidades` vacío con 200. Solo audiencia Interno; el Cliente recibe 404. La usa el `bff` para armar la escolta del detalle de Reacción (`obtenerEmergencia`, DEC-121 #2), que hasta hoy no tenía de dónde leerla.

**Correcciones de texto (sin cambio de schema):**
- `listarBandejaEmergencias` (`bff.yaml` y `mensajeria.yaml`): otro rol interno responde `403`, no `404` (DEC-132). El Cliente sigue con `404`.
- `mensajeria.yaml`: `listarEmergencias`, `activarEmergencia` y `agregarNotaEmergencia` dicen qué roles internos acceden y que el 409 de viaje terminal lo aplica hoy el `bff` (DT-16). `listarEmergencias` declara además la respuesta `403`.

**Cambios:**
- `contracts/openapi/bff.yaml`: rutas `/api/v1/panel/viajes/{id}/emergencias` (GET, POST) y `/api/v1/panel/viajes/{id}/emergencias/{eid}/notas` (POST); schemas `EmergenciaViaje`, `PaginaEmergenciasViaje`, `ActivarEmergenciaInternoEntrada` y `NotaEmergenciaInternoEntrada`.
- `contracts/openapi/mensajeria.yaml`: descripciones y `403` en `listarEmergencias`.
- `contracts/openapi/operacion.yaml`: `obtenerAsignacion` y schema `EscoltaVigente`.
- Clientes Go y TS de `bff`, `mensajeria` y `operacion` regenerados. `VERSION`, `packages/api-client-ts/package.json`, el `version:` de los 8 specs y el encabezado de `contracts/events/INVENTARIO.md` a `0.1.0-tracer.37`.

**Compatibilidad:** compatible. `breaking-openapi` en verde contra `tracer.36` sin allowlist. Sin constantes de enum renombradas en el cliente Go (git-workflow §8). `lint-openapi`, `verify`, `check-version-ts` y `contract-tests` en verde.

**Siguiente (fuera de esta ola):** `pf-svc-mensajeria` revisa los roles (PR #53); `pf-svc-bff` sirve estas tres rutas y las 8 de `tracer.34`, y rechaza la activación sobre viaje terminal; `pf-svc-operacion` sirve `obtenerAsignacion`; `pf-svc-core` cablea el adaptador en proceso.

**Archivos modificados:**
- `VERSION`
- `packages/api-client-ts/package.json`
- `contracts/openapi/_comunes.yaml`, `bff.yaml`, `catalogos.yaml`, `identidad.yaml`, `mensajeria.yaml`, `operacion.yaml`, `realtime.yaml`, `reportes.yaml`
- `contracts/events/INVENTARIO.md`
- `packages/api-client-go/bff/bff.gen.go`, `mensajeria/mensajeria.gen.go`, `operacion/operacion.gen.go`
- `packages/api-client-ts/src/openapi/bff.gen.ts`, `mensajeria.gen.ts`, `operacion.gen.ts`
- `CHANGELOG.md`

## 2026-11-03 [tracer.36] — filtro «viajes en curso» en `reporteViajes` (E8-T17, DT-10)

**Para quién:** `pf-svc-reportes` (aplica el filtro), `pf-svc-bff` (lo propaga) y el panel interno (E8-T17), cuya primera vista del dashboard debe ser «viajes en curso» (decisión de Producto, 2026-11-03).

**Resumen:** ola aditiva en `reportes.yaml` con su espejo en `bff.yaml`. `reporteViajes` gana el parámetro opcional `en_curso` (booleano) y `desde`/`hasta` pasan de obligatorios a opcionales. Sin `en_curso` el comportamiento es el de siempre: `desde` y `hasta` obligatorios, 400 si falta alguno. Con `en_curso=true` devuelve los viajes en estado NO terminal sin importar cuándo se crearon; si además se manda rango, se interseca con la fecha de creación. Antes, un viaje en curso creado fuera del periodo no podía aparecer en la vista.

**Estados «en curso»:** todo estado no terminal según `contracts/estados/` (ADR 19): los terminales son `CERRADO`, `CANCELADO`, `RECHAZADO_POR_AI27` y `RECHAZADO_POR_CLIENTE`. El servicio los deriva de `EstadoViaje.EsTerminal()` del paquete generado; ningún enum se copia a mano. `PATRULLA_EN_CAMINO` (V2, inalcanzable) cuenta como no terminal y no tiene filas.

**Cambios:**
- `contracts/openapi/reportes.yaml` y `bff.yaml`: parámetro `en_curso`; `desde`/`hasta` opcionales en `reporteViajes`. `reporteEstados` no cambia.
- Clientes Go y TS de `reportes` y `bff` regenerados. `VERSION`, `packages/api-client-ts/package.json`, el `version:` de los 8 specs y el encabezado de `contracts/events/INVENTARIO.md` a `0.1.0-tracer.36`.

**Compatibilidad:** compatible en el cable. `breaking-openapi` en verde contra `tracer.35` sin allowlist (hacer opcional un parámetro obligatorio no rompe a un consumidor). `lint-openapi` en verde; el cliente Go compila y pasa `go vet`.

**Atención, rompe la compilación de los consumidores Go:** al volverse opcionales, `ReporteViajesParams.Desde` y `.Hasta` pasan de `MarcaTiempo` a `*MarcaTiempo` en el cliente generado (más `EnCurso *bool`). `repclient.ReporteViajesParams{Desde: desde, Hasta: hasta}` deja de compilar al subir el pin; hay que pasar punteros. Afecta a `pf-svc-reportes` (`reportes.go`) y a `pf-svc-bff` (`internal/agregacion/monitoreo.go`). El valor serializado no cambia. Es el mismo efecto del §8 de git-workflow, y la forma de resolverlo es ajustar al subir el pin. `ReporteEstadosParams` no cambia.

**Siguiente (fuera de esta ola):** `pf-svc-reportes` implementa el filtro y la validación (400 sin `en_curso` y sin rango); `pf-svc-bff` relaja `periodoDe` y propaga `en_curso`; el frontend abre el dashboard con `en_curso=true`.

**Archivos modificados:**
- `VERSION`
- `packages/api-client-ts/package.json`
- `contracts/openapi/_comunes.yaml`, `bff.yaml`, `catalogos.yaml`, `identidad.yaml`, `mensajeria.yaml`, `operacion.yaml`, `realtime.yaml`, `reportes.yaml`
- `contracts/events/INVENTARIO.md`
- `packages/api-client-go/bff/bff.gen.go`, `packages/api-client-go/reportes/reportes.gen.go`
- `packages/api-client-ts/src/openapi/bff.gen.ts`, `packages/api-client-ts/src/openapi/reportes.gen.ts`
- `CHANGELOG.md`

## 2026-11-03 [tracer.35] — dashboard de monitoreo y evidencia del viaje proyectados al `bff` (E8-T17, E6-HU-025/027)

**Para quién:** el panel interno (`pf-web-frontend-internal`, E8-T17), que solo habla con el `bff`. Dos de las tres capacidades de E8-T17 no tenían operación en `bff.yaml`: el dashboard (vivía en `reportes.yaml`) y la evidencia (vivía en `operacion.yaml`). La descarga del expediente ya estaba publicada y no se toca.

**Resumen:** ola aditiva en `bff.yaml` (salvo una ruptura declarada en `operacion.yaml`, ver abajo). Proyecta cinco operaciones al `bff` con los mismos `operationId`, schemas y errores, reenviando a `reportes` y `operacion` (precedente: la bandeja de `mensajeria`, DEC-116). Agrega `nombre` al adjunto para identificar el archivo en la lista de evidencia.

- **Dashboard (reenvío a `reportes`):** `reporteViajes` (`GET /api/v1/reportes/viajes`) y `reporteEstados` (`GET /api/v1/reportes/estados`). Se conservan `proyeccion_al` y `stale` sin recortar: un tablero atrasado se muestra atrasado (DEC-033). `stale` opaco opcional; si falta, el consumidor lo trata como frescura no informada, nunca como fresca (P4).
- **Evidencia (reenvío a `operacion`):** `listarAdjuntos` (`GET /api/v1/viajes/{id}/adjuntos`), `crearIntencionSubidaAdjunto` (`POST .../adjuntos/intenciones-subida`) y `descargarAdjunto` (`GET .../adjuntos/{aid}/descarga`). Los bytes NO pasan por el `bff`: subida y descarga van a la URL de vida corta del object storage; la auditoría la sigue escribiendo `operacion`. El `estado_escaneo` se refresca releyendo `listarAdjuntos` (sondeo, ADR 27).

**Forma:** autorización por rol en el `bff` (DEC-022 #9, DEC-060): `200` para `monitorista`, `supervisor`, `coordinador` y `administrador`; `403` para `jefe_operativo`, `ejecutivo`, `reaccion` y `cliente`. Alcance por unidad (DEC-045) declarado en las descripciones; su aplicación de extremo a extremo es deuda DT-07. DEC-129 (reportes no acota por tenant a la audiencia Interno) se implementa en `pf-svc-reportes` en ola aparte.

**Ruptura declarada:** `nombre` pasa a obligatorio en `IntencionSubidaAdjuntoEntrada` (`operacion.yaml`). Es incompatible contra tracer.34 y está declarada en `rompimientos/v0.1.0-tracer.35.yaml`. Ruptura SEGURA: `crearIntencionSubidaAdjunto` está contratado pero `operacion` aún no lo implementa y ningún consumidor la cablea (grep en `repos/`: solo un binario compilado, sin fuente). Decisión de Producto P5 (E8-T17).

**Cambios:**
- `contracts/openapi/bff.yaml`: dos tags (`reportes`, `adjuntos`), cinco rutas/operaciones y nueve schemas espejo (`FilaViaje`, `ReporteViajes`, `ConteoEstado`, `ReporteEstados`, `Adjunto`, `PaginaAdjuntos`, `IntencionSubidaAdjuntoEntrada`, `IntencionSubidaAdjunto`, `DescargaAdjunto`).
- `contracts/openapi/operacion.yaml`: `nombre` obligatorio en `Adjunto` e `IntencionSubidaAdjuntoEntrada`.
- `rompimientos/v0.1.0-tracer.35.yaml`: nuevo, declara la ruptura de `nombre`.
- Clientes Go y TS de `bff` y `operacion` regenerados. `VERSION`, `packages/api-client-ts/package.json`, el `version:` de los 8 specs y el encabezado de `contracts/events/INVENTARIO.md` a `0.1.0-tracer.35`.

**Compatibilidad:** `bff.yaml` aditivo; `operacion.yaml` con una ruptura intencional declarada. `breaking-openapi` en verde (ruptura en allowlist); `lint-openapi` en verde; cliente Go compila y pasa `go vet`. Las interfaces `ClientWithResponsesInterface` de `bff` ganan métodos: un doble de prueba que las implemente a mano debe añadirlos.

**Siguiente (fuera de esta ola):** `pf-svc-reportes` implementa DEC-129 (no acotar por tenant a Interno) y el filtro "viajes en curso" (DT-10, urgente); `pf-svc-operacion` implementa adjuntos con `nombre`; `pf-svc-bff` sube pin a `tracer.35` y cablea las cinco operaciones; el frontend sube pin cuando lo pida el usuario.

## 2026-11-03 12:53 [tracer.34] — bandeja de Reacción y caso de emergencia por su propio id (DEC-028, DEC-121, E8-T18)

**Para quién:** `pf-svc-mensajeria`, `pf-svc-bff` y el frontend interno (panel de Reacción). Hoy un caso de emergencia solo se alcanza por viaje (`/api/v1/viajes/{id}/emergencias...`), pero Reacción no accede a las acciones ni a la bitácora del viaje: su interfaz es la bandeja y el caso (DEC-028, E8-T18). DEC-121: el caso se direcciona por su propio id (`mensajeria.emergencia.id`).

**Resumen:** ola aditiva en `mensajeria.yaml` y `bff.yaml`. La familia por viaje no cambia y monitoreo la sigue usando.
- `mensajeria`: `GET /api/v1/bandeja/emergencias` (`listarBandejaEmergencias`), sin `{id}`, resuelta por la membresía del sujeto en el pool de Reacción (mismo patrón que `listarTrabajoMiBandeja`, DEC-103). Bajo `/api/v1/emergencias/{eid}`: `obtenerEmergencia`, `listarNotasEmergenciaPorId` (GET `.../notas`), `reclamarEmergenciaPorId`, `liberarReclamoEmergenciaPorId`, `transferirEmergenciaPorId`, `resolverEmergenciaPorId`, `cerrarEmergenciaPorId`.
- `bff`: las mismas ocho operaciones (mismos operationId) bajo `/api/v1/panel/emergencias...`, solo audiencia Interno.
- Sin `agregarNotaEmergenciaPorId`: Reacción lee las notas y no las escribe (DEC-034, DEC-121 #4).

**Forma:**
- Bandeja: fila `EmergenciaReaccion` (id, estado, origen, version_reclamo, reclamo_activo, activada_en, resuelta_en, cerrada_en; sin `viaje_id`, `cliente_id`, `actor_real` ni notas). Excluye los casos `cerrada` y ordena del más antiguo al más reciente por `activada_en`, con desempate por `id` (DEC-121 #3). Pagina por `cursor`, sin `revision`/`desde_revision`.
- Detalle en `mensajeria`: `obtenerEmergencia` devuelve `CasoEmergencia`, que trae `viaje_id`. Es solo para el `bff`, que lo usa para componer.
- Detalle en `bff`: `obtenerEmergencia` devuelve el schema nuevo `DetalleEmergenciaReaccion` = `caso` (`EmergenciaReaccion`) + `viaje` (`ViajeEmergencia`), que el `bff` compone de `operacion` y `catalogos`. `ViajeEmergencia` lleva exactamente los campos de DEC-121 #2: `cliente_nombre`, `estado`, `origen`, `destinos[]` (`nombre`, `fecha_cita`, `arribo`), `fecha_hora_servicio`, `tipo_servicio`, `eta_estimado` y `escolta[]` (`tipo`, `economico`, `placas`, `custodios[]` con `nombre` y `telefono`). Sin `viaje_id`, bitácora, incidencias ni conversación. El tracto y los contenedores de la ficha técnica entran en una ola aditiva posterior, cuando `operacion` implemente la ficha (E8-T12). `estado` y `escolta[].tipo` son `string`, como el resto de tokens del `bff` (no replica enums).
- Notas: `listarNotasEmergenciaPorId` devuelve `PaginaNotasEmergencia` (ítems `NotaEmergencia`, el schema que ya existía), en orden de creación.
- Las acciones calcan entrada, salida y errores de su gemela por viaje; `resolverEmergenciaPorId` devuelve `EmergenciaReaccion`.

**Autorización (en la descripción de cada operación):**
- Reclamar: solo un miembro efectivo de Reacción y solo si nadie tiene el caso; con responsable vigente responde `409` aunque la versión sea la vigente (DEC-125).
- Liberar y transferir: el responsable o cualquier `supervisor`/`coordinador`, sin verificar mando; el resto `403` (DEC-126, atajo de DEC-099; la verificación de mando queda para DT-06).
- Resolver: solo el responsable vigente, con nota de resolución obligatoria; el resto `403`.
- Cerrar: solo Monitorista/Supervisor/Coordinador con alcance sobre el viaje, o Administrador; nunca Reacción ni Ejecutivo (`403`, E8-T18).
- Bandeja, detalle y notas: rol `reaccion`, o `supervisor`/`coordinador` sobre cualquier caso (ver ajuste DEC-129/130/131 abajo).

**Ajuste a DEC-129, DEC-130 y DEC-131 (misma ola, sin subir versión):** solo descripciones y respuestas declaradas; sin operaciones ni schemas nuevos.
- Convenciones en el `info.description` de `mensajeria.yaml` y `bff.yaml`: la audiencia Interno no se acota por el tenant de quien pregunta y el Cliente sigue acotado a su empresa (DEC-129); bandeja única de conversaciones por rol `ejecutivo` (DEC-127) y de emergencias por rol `reaccion` (DEC-130), sin membresía administrada.
- Emergencias por id: `supervisor`/`coordinador` ven la bandeja, el detalle y las notas y liberan o transfieren cualquier caso sin verificar mando (DEC-131, DEC-126); no reclaman ni resuelven. Reemplaza la nota PENDIENTE de `listarBandejaEmergencias`. Otro rol: `404` en la bandeja (no tiene bandeja) y `403` en detalle y notas de un caso que existe.
- Conversaciones (`listarTrabajoMiBandeja`, `listarTrabajoBandeja`, `listarConversaciones`, `obtenerConversacion`, `obtenerConversacionDeViaje`, `listarMensajes` y sus equivalentes del `bff`): `supervisor`/`coordinador` solo leen. Enviar, reclamar, liberar, transferir, marcar atendida y registrar recibos siguen con las reglas del `ejecutivo` (DEC-118, DEC-127) y les responden `403`.
- Respuestas añadidas: `403` en `mensajeria` `obtenerConversacion`, `obtenerConversacionDeViaje`, `listarMensajes` (GET), `registrarReciboEntregado`, `registrarReciboLeido`, `obtenerEmergencia`, `listarNotasEmergenciaPorId`; en `bff` `obtenerConversacion`, `listarMensajes` (GET), `registrarReciboEntregado`, `registrarReciboLeido`, `obtenerEmergencia`, `listarNotasEmergenciaPorId`. `404` en `bff` `listarTrabajoBandeja`, que ya lo recibía de `mensajeria` sin declararlo.
- Clientes Go y TS de `mensajeria` y `bff` regenerados: los structs de respuesta ganan campos `JSON403`/`JSON404`. Aditivo; `breaking-openapi` compatible con `tracer.33`.

**Cambios:**
- `contracts/openapi/mensajeria.yaml`: ocho rutas, `EmergenciaReaccion`, `PaginaBandejaEmergencias`, `PaginaNotasEmergencia` y nota en el encabezado.
- `contracts/openapi/bff.yaml`: ocho rutas de panel; schemas `DetalleEmergenciaReaccion`, `ViajeEmergencia`, `DestinoViajeEmergencia`, `UnidadEscoltaEmergencia`, `CustodioEscoltaEmergencia`, `PaginaNotasEmergencia`, y copias de `EstadoEmergencia`, `OrigenActivacion`, `CasoEmergencia`, `EmergenciaReaccion`, `PaginaBandejaEmergencias`, `NotaEmergencia` y `ResolucionEmergenciaEntrada`.
- Clientes Go y TS de `mensajeria` y `bff` regenerados. `VERSION`, `packages/api-client-ts/package.json`, el `version:` de los 8 specs y el encabezado de `contracts/events/INVENTARIO.md` a `0.1.0-tracer.34`.

**Compatibilidad:** aditivo en el cable. `breaking-openapi` compatible con `tracer.33`; `lint-openapi`, `buf lint`, breaking de eventos, `check-estados`, `check-registro`, `check-tags`, `test-breaking-gate`, `check-version-ts`, `check-reproducible`, `go build`/`go vet`, `tsc` y `check-ts-exports` en verde.
- **Renombrado Go en `bff` (git-workflow §8):** `EstadoEmergencia` comparte `abierta`/`cerrada` con `EstadoConversacion`, así que el generador prefija las constantes: `bff.Abierta`, `bff.Cerrada` y `bff.SoloLectura` pasan a `bff.EstadoConversacionAbierta`, `bff.EstadoConversacionCerrada` y `bff.EstadoConversacionSoloLectura`. El valor serializado no cambia. Ningún repo local usa los nombres cortos hoy.
- Las interfaces Go `ClientInterface`/`ClientWithResponsesInterface` de `mensajeria` y `bff` ganan métodos: un doble de prueba que las implemente a mano debe añadirlos.

**Siguiente (fuera de esta ola):** `pf-svc-mensajeria` implementa las rutas por id, la bandeja y las guardas de DEC-125/DEC-126. `pf-svc-bff` sube pin a `tracer.34`, monta `/api/v1/panel/emergencias...` y compone `DetalleEmergenciaReaccion`.

**Archivos modificados:**
- `VERSION`
- `packages/api-client-ts/package.json`
- `contracts/openapi/_comunes.yaml`, `bff.yaml`, `catalogos.yaml`, `identidad.yaml`, `mensajeria.yaml`, `operacion.yaml`, `realtime.yaml`, `reportes.yaml`
- `contracts/events/INVENTARIO.md`
- `packages/api-client-go/bff/bff.gen.go`, `packages/api-client-go/mensajeria/mensajeria.gen.go`
- `packages/api-client-ts/src/openapi/bff.gen.ts`, `packages/api-client-ts/src/openapi/mensajeria.gen.ts`
- `CHANGELOG.md`

## 2026-11-02 17:50 [tracer.33] — conversación de un viaje resuelta por `viaje_id` en `mensajeria` (E9-T8)

**Para quién:** el `bff` y `pf-svc-core` (E9-T8, conversación del cliente en el portal). El `bff` expone `GET /api/v1/viajes/{id}/conversacion` y reenviaba el `viaje_id` a `obtenerConversacion`, que busca por el `id` propio de la conversación (`mensajeria.conversacion.id`, UUID generado por `mensajeria`). Resultado medido en el core compuesto: `404 conversacion no encontrada`. El contrato no tenía forma de encontrar la conversación de un viaje (`listarConversaciones` no filtra por viaje).

**Resumen:** ola aditiva en `mensajeria.yaml`. Añade `GET /api/v1/viajes/{id}/conversacion` (`obtenerConversacionDeViaje`): `{id}` es el `viaje_id` y la respuesta es el mismo `Conversacion` de `obtenerConversacion`. Con el `id` de la respuesta el llamante sigue con las operaciones por conversación que ya existen (`listarMensajes`, `enviarMensaje`, etc.). Sin schemas nuevos. `bff.yaml` no cambia de superficie.

**Forma:** audiencia Cliente del tenant dueño y miembros internos del pool, misma autorización que `obtenerConversacion`. Sin acceso efectivo responde `404`, igual que si el viaje todavía no tuviera conversación (Addendum §7). Devuelve la conversación no cerrada del viaje (a lo más una por tenant y viaje); si sólo hay cerradas, la más reciente.

**Cambios:**
- `contracts/openapi/mensajeria.yaml`: ruta y operación `obtenerConversacionDeViaje`.
- Clientes Go y TS de `mensajeria` regenerados. `VERSION`, `packages/api-client-ts/package.json`, el `version:` de los 8 specs y el encabezado de `contracts/events/INVENTARIO.md` a `0.1.0-tracer.33`.

**Compatibilidad:** aditivo. `breaking-openapi` compatible con `tracer.32`; `lint-openapi` en verde; cliente Go compila y pasa `go vet`. La interfaz Go `ClientWithResponsesInterface` de `mensajeria` gana un método: un doble de prueba que la implemente a mano debe añadirlo.

**Siguiente (fuera de esta ola):** `pf-svc-mensajeria` implementa la búsqueda por `(tenant_id, viaje_id)`; `pf-svc-bff` sube pin a `tracer.33` y resuelve primero `obtenerConversacionDeViaje` antes de reenviar mensajes y envío por el `id` de la conversación.

**Archivos modificados:**
- `VERSION`
- `packages/api-client-ts/package.json`
- `contracts/openapi/_comunes.yaml`, `bff.yaml`, `catalogos.yaml`, `identidad.yaml`, `mensajeria.yaml`, `operacion.yaml`, `realtime.yaml`, `reportes.yaml`
- `contracts/events/INVENTARIO.md`
- `packages/api-client-go/mensajeria/mensajeria.gen.go`
- `packages/api-client-ts/src/openapi/mensajeria.gen.ts`
- `CHANGELOG.md`

## 2026:11:02 16:52 [tracer.32] — republicación de tracer.31 (el paquete TS de .30 y .31 no se publicó)

**Para quién:** los consumidores TS de `@ai27-tech/contracts` (portal interno), que no podían instalar los tipos de `tracer.30`/`tracer.31`. Deben fijar `0.1.0-tracer.32`. Los consumidores Go **no** necesitan subir pin: `tracer.30` y `tracer.31` siguen válidos para Go (ambos tags, raíz y `packages/api-client-go/`, existen sobre el mismo commit).

**Resumen:** el job `publicar` de `v0.1.0-tracer.30` y `v0.1.0-tracer.31` falló en "Verificar que el tag coincide con VERSION": `packages/api-client-ts/package.json` se quedó en `0.1.0-tracer.29` (el bump es manual y en esas dos olas se omitió el archivo). El paquete npm de .30 y .31 nunca se publicó. Los tags publicados son inmutables (precedente DEC-114: tracer.26 retirado, tracer.27 republicado), así que no se mueven ni se recrean: `tracer.32` reempaqueta la misma superficie de `tracer.31` con `package.json` alineado. Para TS, .30 y .31 quedan retirados de facto.

**Cambios:**
- `VERSION`, `packages/api-client-ts/package.json`, el `version:` de los 8 specs OpenAPI y el encabezado de `contracts/events/INVENTARIO.md` (que se había quedado en `tracer.30`) a `0.1.0-tracer.32`. Sin cambios de superficie: el diff contra `tracer.31` es sólo la cadena de versión; `make generate` no produce diferencias en los clientes.
- Nuevo `scripts/check-version-ts.sh` (objetivo `make check-version-ts`): la comprobación VERSION ↔ `package.json` que sólo vivía en `publicar` se extrajo a un script y ahora la llama también `verificar`, en cada PR, antes de que exista el tag. `publicar` llama al mismo script.

**Compatibilidad:** sin rupturas contra `tracer.31` (`breaking-openapi` compatible). Go: sin acción. TS: fijar `tracer.32`.

**Archivos modificados:**
- `VERSION`
- `packages/api-client-ts/package.json`
- `contracts/openapi/_comunes.yaml`, `bff.yaml`, `catalogos.yaml`, `identidad.yaml`, `mensajeria.yaml`, `operacion.yaml`, `realtime.yaml`, `reportes.yaml`
- `contracts/events/INVENTARIO.md`
- `scripts/check-version-ts.sh` (nuevo)
- `Makefile`
- `.github/workflows/contracts.yml`
- `CHANGELOG.md`

## 2026-10-30 [tracer.31] — bandeja del pool sin `{id}` en `mensajeria` (E8-T15, DEC-103)

**Para quién:** el `bff` (y a través de él, el portal interno), que ya expone `GET /api/v1/bandeja/trabajo` sin `{id}` pero no tenía una operación de `mensajeria` a la que reenviar: `listarTrabajoBandeja` exige el `{id}` de la bandeja y el `bff` no tiene de dónde sacarlo (cola única, DEC-103; los claims no traen `bandeja_id`, DEC-053). Cierra el hueco de E8-T15 (opción A).

**Resumen:** ola aditiva en `mensajeria.yaml`. Añade `GET /api/v1/bandeja/trabajo` (`listarTrabajoMiBandeja`), hermana sin `{id}` de `listarTrabajoBandeja`: `mensajeria` resuelve la bandeja de chat del sujeto desde su membresía efectiva del pool. Mismo `TrabajoBandeja`, mismos `cursor`/`desde_revision`, mismo `409 stream_resync_required`. La ruta con `{id}` se conserva para usos administrativos. Sin schemas nuevos.

**Forma:** el sujeto sin pool de chat recibe `404` (como bandeja inexistente). La autoridad sigue siendo la membresía efectiva, no el rol (Addendum §7).

**Cambios:**
- `contracts/openapi/mensajeria.yaml`: ruta y operación `listarTrabajoMiBandeja`.
- Clientes Go y TS regenerados. `VERSION` y bump lockstep de los 8 specs a `0.1.0-tracer.31`.

**Compatibilidad:** aditivo. `breaking-openapi` compatible con `tracer.30`; `lint-openapi` en verde; cliente Go compila y pasa `go vet`.

**Siguiente (fuera de esta ola):** `pf-svc-mensajeria` implementa la resolución de la bandeja de chat del sujeto (query sobre `pool_membresia` ⋈ `bandeja` tipo `chat`); `pf-svc-bff` sube pin a `tracer.31` y reemplaza el stub `Roto` de `ListarTrabajoBandeja` por el reenvío a `listarTrabajoMiBandeja`.


## 2026-10-30 [tracer.30] — superficie interna de bandeja y conversación en el `bff` (E8-T15, DEC-103/DEC-107)

**Para quién:** el portal interno (`pf-web-frontend-internal`), que ya puede atender la bandeja compartida y la conversación del pool (cola de trabajo, reclamo versionado, transferencia, atención y recibos) por la puerta única del `bff`, sin llamar a `mensajeria` directo.

**Resumen:** ola aditiva en `bff.yaml`. Proyecta al `bff` las 10 operaciones internas de bandeja y conversación que hasta ahora solo vivían en `mensajeria.yaml`: `listarTrabajoBandeja`, `obtenerConversacion`, `listarMensajes`, `enviarMensaje`, `reclamarConversacion`, `liberarReclamo`, `transferirConversacion`, `marcarAtendida`, `registrarReciboEntregado` y `registrarReciboLeido`. Mismos operationId, schemas y códigos de error que `mensajeria`; el `bff` reenvía con sus guardas de alcance/rol y no añade lógica de dominio. No incluye `listarConversaciones`, adjuntos ni auditoría (fuera de alcance de la ola).

**Decisiones de forma:**
- **Cola única e implícita (DEC-103):** la ruta de bandeja es `GET /api/v1/bandeja/trabajo`, SIN `{id}`. El `bff` resuelve la bandeja del sujeto desde los claims de la sesión y reenvía a `mensajeria.listarTrabajoBandeja`; el frontend no pasa identificador de bandeja. Conserva `cursor` (paginación) y `desde_revision` (catch-up por `RevisionBandeja`), con `409 stream_resync_required` fuera de ventana.
- **Sin `motivo_override` (DEC-107):** el body de envío es el nuevo `EnviarMensajeInternaEntrada`, igual a `EnviarMensajeEntrada` de `mensajeria` pero SIN `motivo_override`. DEC-107 cerró el override de supervisor en V1 y `mensajeria` rechaza con 400 cualquier envío que lo traiga, así que el `bff` no lo expone. Conserva `client_message_id`, `cuerpo` (minLength 1), `adjuntos_ids` y `version_reclamo_esperada` (obligatorio para interno).
- **Schemas completos (DEC-006 invertido):** la superficie interna usa los schemas completos, no vistas recortadas como la de cliente: `Conversacion` con `bandeja_id` y `reclamo_activo`, `Mensaje` con `actor_real` y `rol_al_enviar`. La audiencia interna sí ve el estado canónico, el reclamo y el actor real. No se crean tipos `...Interno`.

**Cambios:**
- `contracts/openapi/bff.yaml`: 10 rutas/operaciones nuevas; schemas `SecuenciaMensaje`, `RevisionBandeja`, `VersionReclamo`, `Audiencia`, `EstadoConversacion`, `Conversacion`, `TrabajoBandeja`, `Mensaje`, `PaginaMensajes`, `EnviarMensajeInternaEntrada`, `Reclamo`, `VersionEsperadaEntrada`, `TransferenciaEntrada`, `ReciboEntrada`; respuestas comunes `ConflictoVersion` y `ResyncRequerido` (bloque `components/responses` nuevo en `bff.yaml`).
- Clientes Go y TS regenerados. `VERSION`, 8 specs + `_comunes`, paquete TS e `INVENTARIO.md` a `0.1.0-tracer.30`.

**Compatibilidad:** aditivo. `breaking-openapi` compatible con `tracer.29`; `lint-openapi` en verde; clientes Go compilan y pasan `go vet`.

**Siguiente (fuera de esta ola):** `pf-svc-bff` sube pin a `tracer.30` y monta los 10 reenvíos a `mensajeria` con las guardas de alcance/rol y la resolución de la bandeja del sujeto desde los claims.

## 2026-10-30 [tracer.29] — cursor de dominio en el bootstrap de la conversación del cliente (E9-T8, ADR 28 §2)

**Para quién:** el portal cliente (`pf-web-frontend-client`), que al abrir una conversación recibe ahora el cursor con el que pedir el catch-up, sin derivarlo del último mensaje listado.

**Resumen:** ola aditiva en `bff.yaml`. Agrega `ultima_secuencia` al schema `ConversacionCliente`, el cursor de dominio que ADR 28 §2 exige en la respuesta de bootstrap. El cliente abre la conversación (`obtenerConversacion` → `ultima_secuencia`) y pide los posteriores con `listarMensajes?despues_de=`. Es el mismo patrón que la vista interna de `mensajeria` ya tenía (`Conversacion.UltimaSecuencia`), ahora proyectado también a la vista de cliente, que lo recortaba.

**Decisiones de forma:**
- `ultima_secuencia` entra en `required`: un cursor que a veces falta no es un cursor confiable, y `mensajeria` siempre lo calcula (0 si la conversación no tiene mensajes). `breaking-openapi` lo considera compatible porque es un campo de respuesta (solo el servidor lo produce; un cliente que lo ignora no se rompe).
- Es el gap de §2 que la opción A de DT-01 cierra. El push vivo por SSE (opción C) sigue en `docs/DEUDA-TECNICA.md`.

**Cambios:**
- `contracts/openapi/bff.yaml`: campo `ultima_secuencia` (int64, cursor de dominio) en `ConversacionCliente`, agregado a `required`.
- Clientes Go y TS regenerados. `VERSION`, 8 specs + `_comunes`, paquete TS e `INVENTARIO.md` a `0.1.0-tracer.29`.

**Compatibilidad:** aditivo. `breaking-openapi` compatible con `tracer.28`; `lint-openapi` en verde; clientes Go compilan y pasan `go vet`.

**Siguiente (fuera de esta ola):** `pf-svc-bff` sube pin a `tracer.29` y mapea `c.UltimaSecuencia` en `aConversacionCliente`.

## 2026-10-30 [tracer.28] — tipos de servicio para el wizard de solicitud del cliente (E9-T4)

**Para quién:** el portal cliente (`pf-web-frontend-client`), que ya puede poblar el selector de tipo de servicio del wizard de solicitud (E1-HU-001) desde el `bff`, sin llamar a `catalogos` directo.

**Resumen:** ola aditiva en `bff.yaml`. Agrega `GET /api/v1/catalogos/tipos-servicio` (`listarTiposServicio`), proyección espejo de `catalogos.listarValoresCatalogo` para el único tipo que el portal cliente necesita: `tipos_servicio`. Schemas nuevos recortados: `TipoServicioCliente` (`codigo`, `etiqueta`) y `PaginaTiposServicio`.

**Decisiones de forma:**
- El `bff` NO expone el `{tipo}` genérico al cliente. De las cinco familias del enum `TipoCatalogo`, solo `tipos_servicio` es de cara al cliente; las otras (`zonas_riesgo`, etc.) son operativas internas y no deben llegar al portal. Por DEC-017, rutas/marcas/kit son texto libre, no catálogo.
- Vista mínima: `codigo` y `etiqueta`, sin `estado` ni `version`. El `bff` filtra a los `activo` al reenviar (un valor inactivo no es seleccionable), mismo criterio que `listarClientes`.

**Cambios:**
- `contracts/openapi/bff.yaml`: ruta `listarTiposServicio`; schemas `TipoServicioCliente`, `PaginaTiposServicio`.
- Clientes Go y TS regenerados. `VERSION`, 8 specs + `_comunes`, paquete TS e `INVENTARIO.md` a `0.1.0-tracer.28`.

**Compatibilidad:** aditivo. `breaking-openapi` compatible con `tracer.27`; `lint-openapi` en verde; clientes Go compilan y pasan `go vet`.

**Siguiente (fuera de esta ola):** `pf-svc-bff` sube pin a `tracer.28` y monta la ruta (reenvío a `catalogos.listarValoresCatalogo` con `tipo=tipos_servicio`, filtro a activos, recorte a la vista de cliente).

## 2026:10:30 13:10 [tracer.27] — republicación de tracer.26 (el release de .26 quedó a medias)

**Resumen:** Ola de republicación: sube la versión contractual a `0.1.0-tracer.27` sin cambiar ninguna superficie. El job `publicar` de `tracer.26` falló antes de publicar el paquete npm, el GitHub Release y los contract tests (murió en el check del tag Go, corregido aparte). Los tags de `.26` quedaron en el origen pero el release quedó a medias y una prerelease es inmutable (no se recrea: así se retiraron tracer.1 y .2). `.27` reempaqueta el mismo árbol de contrato bajo un número publicable y limpio.

**Contexto:** `.26` traía la paginación por secuencia de la conversación cliente (E9-T8); ese contenido ya está en `-m`. `.27` no agrega superficie: su único diff contra `.26` es el número de versión, así que el breaking check contra la línea base `tracer.26` sale "compatible" y no necesita archivo en `rompimientos/`. Gonzalo, que esperaba `.26`, fija `.27`.

**Cambios:**
- `VERSION` y `packages/api-client-ts/package.json` a `0.1.0-tracer.27`.
- `version:` de los 8 specs OpenAPI (`_comunes`, bff, catalogos, identidad, mensajeria, operacion, realtime, reportes) y el encabezado de `contracts/events/INVENTARIO.md` a `0.1.0-tracer.27`.
- Clientes Go y TS regenerados (`make generate`): sólo cambia la cadena de versión embebida.

**Compatibilidad:** sin rupturas contra `tracer.26` (`breaking-openapi` en verde, "compatible"). Ningún consumidor afectado.

**Archivos modificados:**
- `VERSION`
- `packages/api-client-ts/package.json`
- `contracts/openapi/_comunes.yaml`, `bff.yaml`, `catalogos.yaml`, `identidad.yaml`, `mensajeria.yaml`, `operacion.yaml`, `realtime.yaml`, `reportes.yaml`
- `contracts/events/INVENTARIO.md`
- artefactos regenerados en `packages/api-client-go/` y `packages/api-client-ts/`

## 2026:10:30 12:45 — corrección: `check-tags.sh` acepta tags Go ligeros

**Resumen:** El check del tag del módulo Go (`--verificar-tag-go`) consultaba al origen sólo la ref pelada `^{}`, que únicamente resuelve tags **anotados**. Cuando el paso de publicación salta la creación del tag porque ya existe en el origen como tag **ligero** (creado fuera de banda), el check lo daba por inexistente y fallaba. Así reventó el job `publicar` de `v0.1.0-tracer.26` (su tag Go `packages/api-client-go/v0.1.0-tracer.26` era ligero), aunque el tag apuntaba al commit correcto del release.

**Cambios:**
- `scripts/check-tags.sh`: la consulta a `git ls-remote` pide ambas refs (plano y `^{}`) y `awk 'END{print}'` toma la pelada si existe (anotado) o la plana si no (ligero). El check pasa con cualquiera de los dos tipos de tag.

**Archivos modificados:**
- `scripts/check-tags.sh`

## 2026-10-29 [tracer.26] — corrección: paginación de la conversación cliente por secuencia (E9-T8)

**Resumen:** Corrige `listarMensajesViaje` (`bff.yaml`), introducida en tracer.25: se había definido con cursor opaco (`cursor` + `PaginaMensajesCliente.cursor_siguiente`), pero `mensajeria.listarMensajes` pagina **por secuencia de dominio** (`antes_de`/`despues_de`/`limite`, respuesta con `hay_mas`). El `bff` ahora refleja esa forma en vez de esconderla tras un cursor que tendría que fabricar.

**Contexto:** Al implementar el reenvío del `bff` (paso B.2) se detectó el desajuste: mensajería pagina un chat por secuencia canónica a propósito (Addendum §9), para que el cliente pida "lo nuevo desde la secuencia N" con `despues_de` al reconectar (catch-up). El cursor opaco de tracer.25 ocultaba justo esa capacidad y obligaba al `bff` a codificar/decodificar secuencias. Corregir el contrato es lo correcto; no hay consumidor que romper: ningún frontend había cableado la op (grep vacío en `pf-web-frontend-client`/`internal`).

**Cambios:**
- `contracts/openapi/bff.yaml`: `listarMensajesViaje` cambia el query `cursor` por `antes_de`/`despues_de`/`limite` (mutuamente excluyentes; sin ninguno, los más recientes). `PaginaMensajesCliente` cambia `cursor_siguiente` por `hay_mas` (bool).
- `rompimientos/v0.1.0-tracer.26.yaml`: declara la única ruptura intencional (quitar `cursor`/`cursor_siguiente` de esa ruta).
- Clientes Go y TS regenerados. `VERSION`, 8 specs + `_comunes`, paquete TS e `INVENTARIO.md` a `0.1.0-tracer.26`.

**Compatibilidad:** una ruptura intencional declarada en la allowlist de tracer.26 (ningún consumidor afectado). `lint-openapi` en verde; clientes Go compilan y pasan `go vet`.

**Siguiente (fuera de esta ola):** `pf-svc-bff` sube pin a `tracer.26` y monta las tres rutas de conversación reenviando los params de paginación por secuencia tal cual (paso B.2).

## 2026-10-29 [tracer.25] — conversación del viaje para audiencia Cliente (E9-T8 / DEC-029)

**Resumen:** Ola aditiva que da al portal cliente la conversación del viaje. Agrega tres operaciones en `bff.yaml` ancladas al viaje (nunca al `conversacion_id`): `obtenerConversacionViaje` (`GET /viajes/{id}/conversacion`), `listarMensajesViaje` (`GET /viajes/{id}/conversacion/mensajes`), `enviarMensajeViaje` (`POST` misma ruta). Schemas nuevos recortados: `ConversacionCliente`, `MensajeCliente`, `PaginaMensajesCliente`, `EnviarMensajeClienteEntrada`. Patrón de la familia `emergencias`: el `bff` reenvía a `mensajeria` con audiencia Cliente y recorta la vista.

**Contexto:** Solicitud de `pf-web-frontend-client` (E9-T8), decidida en DEC-029 (chat por viaje), DEC-021 (alias "AI27 Operations", nunca el actor real) y DEC-014 (el cliente ve atendido/resuelto, no recibos individuales). El servicio ya monta los GET de lectura (`mensajeria` B.0); esta ola proyecta la superficie de cliente al `bff`.

**Forma de la vista de cliente:**
- `MensajeCliente` expone `id`, `secuencia` (dominio), `cuerpo`, `enviado_en`, `de_cliente` (bool). NUNCA `actor_real`, rol interno, reclamo ni alias crudo: AI27 se presenta como "AI27 Operations" del lado del frontend (DEC-021).
- `ConversacionCliente` expone `viaje_id`, `estado` (`abierta`/`solo_lectura`/`cerrada`) y `atendida` (bool, DEC-014). Sin `conversacion_id`, bandeja, reclamo ni pool.
- Envío idempotente por `client_message_id`; sin `version_reclamo_esperada` ni `motivo_override` (superficie interna).
- `409 conversacion_solo_lectura` al enviar tras vencer la ventana del cierre (DEC-030/DEC-041). SSE fuera de alcance (V1 = HTTP + polling).

**Cambios:**
- `contracts/openapi/bff.yaml`: tres rutas bajo `/api/v1/viajes/{id}/conversacion[...]`; schemas `ConversacionCliente`, `MensajeCliente`, `PaginaMensajesCliente`, `EnviarMensajeClienteEntrada`. `mensajeria.yaml` sin cambios (la superficie interna ya existe; B.0 montó sus GET en el servicio).
- Clientes Go y TS regenerados. `VERSION`, 8 specs + `_comunes`, paquete TS e `INVENTARIO.md` a `0.1.0-tracer.25`.

**Compatibilidad:** aditivo. `make breaking-openapi` compatible con `tracer.24`. `lint-openapi` y `breaking-openapi` en verde; clientes Go compilan y pasan `go vet`.

**Siguiente (fuera de esta ola):** `pf-svc-bff` sube pin a `tracer.25` y monta las tres rutas (check de audiencia Cliente + reenvío a `mensajeria` + recorte al schema de cliente). Es el paso B.2.

**Archivos modificados:**
- `contracts/openapi/bff.yaml`, los otros siete specs y `_comunes.yaml` (solo `info.version`), `VERSION`, `contracts/events/INVENTARIO.md`
- `packages/api-client-go/bff/bff.gen.go`, `packages/api-client-ts/src/openapi/bff.gen.ts`, `packages/api-client-ts/package.json`
- `CHANGELOG.md`

## 2026-10-29 [tracer.24] — motivo de cierre tipado y códigos de 409 del cierre (E8-T14 / DEC-113)

**Resumen:** Ola aditiva que cierra el atajo del motivo de cierre y hace distinguibles los rechazos del cierre. (1) `TransicionEntrada` (operacion y bff) gana `motivo_cierre` opcional, enum `MotivoCierre` = `[normal, por_incidencia]`; sustituye el puente que leía el motivo de `causa`. Se retira `bitacora` del catálogo (DEC-113: era una cita a DEC-013 sin respaldo). (2) El 409 de `transicionarViaje` (operacion y bff) declara los códigos de máquina por causa: `transicion_no_permitida`, `cierre_anticipado_solo_por_incidencia`, `cierre_anticipado_requiere_incidencia`.

**Contexto:** Brief de cierre de `pf-web-frontend-internal` (E8-T14), secciones A1 y A2. El motivo de cierre viajaba en `causa` (texto libre) por un atajo que el propio código de `operacion` marcaba; `bitacora` era un tercer motivo citado a DEC-013 sin que DEC-013 lo respalde (DEC-113 lo retira). Los distintos 409 del cierre solo se distinguían por mensaje libre.

**Alcance y límite (importante):** esta ola solo DECLARA los códigos de 409 en el contrato. Emitirlos de verdad en runtime (que `operacion` pueble el código y el `bff` lo propague en vez de aplanar a `conflicto` genérico) es una tarea de plataforma aparte (A3/B1 del brief, DEC-111, diferida): requiere un código de máquina en `PlatformError`, que afecta a todos los servicios. Hasta entonces el cliente recibe `codigo: conflicto`; el contrato ya fija los nombres para cuando el runtime los emita.

**Cambios:**
- `contracts/openapi/operacion.yaml`: schema `MotivoCierre` (enum); `TransicionEntrada.motivo_cierre`; códigos de 409 en `transicionarViaje`.
- `contracts/openapi/bff.yaml`: espejo de `MotivoCierre` + `motivo_cierre` en `TransicionEntrada`; códigos de 409 en `transicionarViaje` (la interna; `transicionarViajeCliente` no cambia).
- Clientes Go y TS regenerados (`make generate`). `VERSION`, los 8 specs y `_comunes`, el paquete TS y el encabezado de `INVENTARIO.md` a `0.1.0-tracer.24`.

**Compatibilidad:** aditivo. `motivo_cierre` es opcional; los códigos de 409 son documentación de un `Error` que ya existía. `make breaking-openapi` compatible con `tracer.23`. `lint-openapi` y `breaking-openapi` en verde; clientes Go compilan y pasan `go vet`.

**Siguiente (fuera de esta ola):** `pf-svc-operacion` migra `validarCierre` a leer `motivo_cierre` y retira `bitacora` del catálogo (pasa a 400); `pf-svc-bff` sube pin y propaga el campo. Son los pasos A.2 y A.3 del plan de la Ola A.

**Archivos modificados:**
- `contracts/openapi/operacion.yaml`, `contracts/openapi/bff.yaml`, los otros seis specs y `_comunes.yaml` (solo `info.version`), `VERSION`, `contracts/events/INVENTARIO.md`
- `packages/api-client-go/{operacion,bff}/*.gen.go`, `packages/api-client-ts/src/openapi/{operacion,bff}.gen.ts`, `packages/api-client-ts/package.json`
- `CHANGELOG.md`

## 2026-10-29 [tracer.23] — transición del viaje para audiencia Cliente: cancelar / rechazar (E9-T7 / DEC-111)

**Resumen:** Ola aditiva que da al portal cliente la única acción de escritura que le faltaba sobre el ciclo de vida del viaje: cancelar o rechazar. Agrega `transicionarViajeCliente` = `POST /api/v1/viajes/{id}/transiciones-cliente` en `bff.yaml`, reenvío a `operacion.transicionarViaje` con audiencia Cliente. Ruta y `operationId` propios (sufijo `Cliente`, patrón de la familia `emergencias`), separados de la superficie interna `transicionarViaje`. Devuelve `ViajeSeguimiento` (la vista de cliente), no `ViajeDetalle`. Reusa `TransicionEntrada`; no agrega esquemas.

**Contexto:** Solicitud de `pf-web-frontend-client` (E9-T7, DEC-111), verificada contra `tracer.21`. El `bff` no exponía ninguna transición de cliente; la única `transicionarViaje` es superficie interna (E8-T8) y devuelve el detalle canónico que la vista de cliente oculta (DEC-006). La máquina de estados ya tiene las aristas de disparador `cliente` (`→ CANCELADO`, `→ RECHAZADO_POR_CLIENTE`); el hueco era de superficie y audiencia.

**Decisión de forma (DEC-111):** operación separada, no ampliar la interna. Acotada a lo que el cliente origina. `operacion` es la única autoridad de transición y aplica el aislamiento por tenant (un cliente solo su viaje, tenant = cliente DEC-112; viaje ajeno → 404) y la facultad (solo `CANCELADO`/`RECHAZADO_POR_CLIENTE`); el `bff` filtra audiencia Cliente y reenvía. El `motivo` (`causa`) es obligatorio en ambas acciones (DEC-111, supera DEC-020 #7); lo valida `operacion`.

**Respuestas:** `200 ViajeSeguimiento` / `400` (cuerpo inválido o motivo faltante) / `401` / `403` (arista no permitida o fuera de alcance) / `404` / `409 transicion_no_permitida`.

**Nota 401 vs 403:** `operacion` responde `401` a la arista no permitida porque la plataforma aún no tiene un `403` propio (categorías 400/401/404/409); el contrato declara `403` por fidelidad a la facultad. Alinear 401→403 en `pf-pkg-platform-go/errors` es un pendiente ratificado (DEC-111, notas). No bloquea E9-T7.

**Cambios:**
- `contracts/openapi/bff.yaml`: ruta `POST /api/v1/viajes/{id}/transiciones-cliente` (`transicionarViajeCliente`), reenvía a `operacion.transicionarViaje`; respuesta `ViajeSeguimiento`. `operacion.yaml` sin cambios (la transición y sus guardas ya viven ahí; el motivo obligatorio del cliente es guarda de servidor, no de contrato).
- Clientes Go y TS regenerados (`make generate`). `VERSION`, los ocho specs y `_comunes.yaml`, el paquete TS y el encabezado de `INVENTARIO.md` a `0.1.0-tracer.23`.

**Compatibilidad:** aditivo. `make breaking-openapi` confirma los ocho specs compatibles con `tracer.22` (solo se agregó una ruta nueva). Sin entrada en `rompimientos/`. `lint-openapi` y `breaking-openapi` en verde; clientes Go compilan y pasan `go vet`.

**Archivos modificados:**
- `contracts/openapi/bff.yaml`, los otros siete specs y `_comunes.yaml` (solo `info.version`), `VERSION`, `contracts/events/INVENTARIO.md` (encabezado de ola)
- `packages/api-client-go/bff/bff.gen.go`, `packages/api-client-ts/src/openapi/bff.gen.ts`, `packages/api-client-ts/package.json`
- `CHANGELOG.md`

## 2026-10-29 [tracer.22] — lectura de incidencias del viaje (E8-T13 / DEC-110)

**Resumen:** Ola aditiva que cierra la última pieza del histórico operativo del panel interno: la **lectura** de incidencias. Agrega `listarIncidencias` = `GET /api/v1/viajes/{id}/incidencias` en `operacion` y su espejo de reenvío en `bff`, más el esquema `PaginaIncidencias` en ambos. Espejo exacto de `listarEstadias`/`listarBitacora`: paginación por `cursor`, respuestas `200 PaginaIncidencias` / `401` / `404`. El esquema `Incidencia` no cambia.

**Contexto:** Solicitud de `pf-web-frontend-internal` (E8-T13, DEC-110), verificada contra `tracer.21`. En `.21` el histórico quedó con abrir/resolver incidencia pero sin lectura: el frontend podía mostrar incidencias abiertas/resueltas en la sesión viva, pero al recargar el histórico de incidencias previas quedaba invisible. DEC-105 proyectó siete operaciones del histórico pero no incluyó la lectura de incidencias; DEC-110 la autoriza. A diferencia de lo que suponía el brief, `operacion` **no** exponía `listarIncidencias`: hubo que agregarla ahí primero, porque el `bff` es reenvío puro (DEC-105 §1).

**Decisión de forma (DEC-110):** `operationId` idéntico en `operacion` y `bff` (`listarIncidencias`), patrón DEC-105 §2. Paginación por `cursor` por consistencia con bitácora/estadías. Respuestas `200/401/404`, iguales a `listarEstadias`/`listarBitacora` del `bff` (sin `403` por paridad con los otros dos espejos de lectura del histórico). `tipo_interno` sigue `string` crudo (audiencia interna, DEC-105 §5); el curado al cliente (DEC-006) queda fuera de esta superficie. El histórico es append-only: la lista incluye incidencias `en_atencion` y `resuelta`. No se agrega ningún campo a `Incidencia`.

**Cambios:**
- `contracts/openapi/operacion.yaml`: ruta `GET /api/v1/viajes/{id}/incidencias` (`listarIncidencias`); esquema `PaginaIncidencias`.
- `contracts/openapi/bff.yaml`: ruta espejo `GET /api/v1/viajes/{id}/incidencias` (`listarIncidencias`, reenvía a `operacion`); esquema espejo `PaginaIncidencias`.
- Clientes Go y TS regenerados (`make generate`). `VERSION`, los ocho specs y `_comunes.yaml`, el paquete TS y el encabezado de `INVENTARIO.md` a `0.1.0-tracer.22`.

**Compatibilidad:** aditivo. `make breaking-openapi` confirma los ocho specs compatibles con `tracer.21` (solo se agregó un `GET` y un esquema; nada se estrechó ni se quitó). Sin entrada en `rompimientos/`. `lint-openapi` y `breaking-openapi` en verde; clientes Go compilan y pasan `go vet`.

**Archivos modificados:**
- `contracts/openapi/operacion.yaml`, `contracts/openapi/bff.yaml`, los otros seis specs y `_comunes.yaml` (solo `info.version`), `VERSION`, `contracts/events/INVENTARIO.md` (encabezado de ola)
- `packages/api-client-go/{operacion,bff}/*.gen.go`, `packages/api-client-ts/src/openapi/{operacion,bff}.gen.ts`, `packages/api-client-ts/package.json`
- `CHANGELOG.md`

## 2026-10-23 [tracer.21] — ficha técnica del viaje (E8-T12) e histórico operativo en el `bff` (E8-T13)

**Resumen:** Ola aditiva que combina dos solicitudes del panel interno. (1) **E8-T12 / DEC-104:** la ficha técnica del viaje gana lectura y escritura parcial. En `operacion`: ruta `GET|PATCH /api/v1/viajes/{id}/ficha` (`obtenerFicha`/`guardarFicha`), esquemas `FichaTecnica`/`FichaTecnicaEntrada`/`Tracto`/`Contenedor`; `tipo_servicio` ahora se lee en `Viaje` (solo lectura); `tracto` se captura en `CrearViajeEntrada`; `Destino` gana `arribo`. En `catalogos`: catálogo de GPS nuevo `GET /api/v1/gps` (`listarGps`→`PaginaGps`/`DispositivoGps`). Todo proyectado al `bff`. (2) **E8-T13 / DEC-105:** siete reenvíos del histórico al `bff` (bitácora, incidencias, estadías), espejo de operaciones que ya existían en `operacion`.

**Contexto:** Dos solicitudes de `pf-web-frontend-internal` (E8-T12 ficha técnica, E8-T13 histórico), decididas en DEC-104 y DEC-105. Se publican en una sola ola porque no se solapan (tocan zonas distintas de `bff.yaml`, sin colisión de nombres) y ambas estaban cerradas. Ambas DEC apuntaban al "siguiente tracer libre tras `.20`": es `tracer.21`.

**E8-T12 (ficha, DEC-104):** el tracto pasa a objeto `{placas, economico, marca, modelo, color}` (texto libre, opcional) porque Operación buscará por placa/económico — supera el "texto libre" de DEC-011 #2; como el cliente también lo captura, entra además en `CrearViajeEntrada`. Contenedores `0..N` con los campos del sistema actual (`economico/placas/sello/color`). La ficha es editable e incremental (DEC-043 #3): el PATCH no exige ningún campo y en V1 ningún campo de ficha gatea transiciones de estado. La escolta NO se recaptura: se deriva de la asignación (DEC-044). `tipo_servicio` es solo lectura (valores de catálogo aún pendientes, por eso `string` y no enum). GPS como referencia al catálogo registrado, sin posición en vivo (DEC-012/047); el selector recibe solo dispositivos activos (filtro en servidor); no se gatea exclusividad de GPS por viaje.

**E8-T13 (histórico, DEC-105):** siete reenvíos con guardas de alcance/rol del `bff`, sin lógica de dominio, `operationId` idénticos a `operacion`: `listarBitacora`, `registrarEntradaBitacora`, `abrirIncidencia` (`409 condicion_ya_abierta`), `resolverIncidencia`, `listarEstadias`, `abrirEstadia`, `cerrarEstadia` (`409 estadia_ya_cerrada`). `operacion.yaml` no cambia para esto (las siete ya existían). `tipo_interno` de incidencia se mantiene `string` (sin enum aún; se tipificará cuando Operación entregue el catálogo). Se preserva el curado al cliente fuera del contrato interno (DEC-006) y la duración de estadía derivada sin `prolongada` (DEC-038).

**Cambios:**
- `contracts/openapi/operacion.yaml`: ruta `GET|PATCH /api/v1/viajes/{id}/ficha`; esquemas `FichaTecnica`, `FichaTecnicaEntrada`, `Tracto`, `Contenedor`; `Viaje.tipo_servicio` (lectura, `nullable`); `CrearViajeEntrada.tracto`; `Destino.arribo`.
- `contracts/openapi/catalogos.yaml`: ruta `GET /api/v1/gps` (`listarGps`); esquemas `DispositivoGps`, `PaginaGps`.
- `contracts/openapi/bff.yaml`: rutas espejo `GET|PATCH /viajes/{id}/ficha`, `GET /gps`, y las 7 del histórico (`/bitacora`, `/incidencias`, `/incidencias/{iid}`, `/estadias`, `/estadias/{eid}`); esquemas espejo de ficha, GPS y todo el histórico; `ViajeInterno` gana `tipo_servicio` y `arribo` en el destino embebido.
- Clientes Go y TS regenerados (`make generate`). `VERSION`, los ocho specs, el paquete TS y el encabezado de `INVENTARIO.md` a `0.1.0-tracer.21`.

**Compatibilidad:** aditivo. `make breaking-openapi` confirma los ocho specs compatibles con `tracer.20`. Todos los campos nuevos son opcionales o rutas/esquemas de adición. Sin entrada en `rompimientos/`. `lint-openapi`, `verify` (incl. `check-estados` 13 estados), `breaking-openapi` y `check-ts-exports` en verde; clientes Go compilan y pasan `go vet`.

**Archivos modificados:**
- `contracts/openapi/operacion.yaml`, `contracts/openapi/catalogos.yaml`, `contracts/openapi/bff.yaml`, los otros cinco specs y `_comunes.yaml` (solo `info.version`), `VERSION`, `contracts/events/INVENTARIO.md` (encabezado de ola)
- `packages/api-client-go/{operacion,catalogos,bff}/*.gen.go`, `packages/api-client-ts/src/openapi/{operacion,catalogos,bff}.gen.ts`, `packages/api-client-ts/package.json`
- `CHANGELOG.md`

## 2026-10-26 [tracer.20] — brechas de E8-T11 y E8-T5: selector de cliente, `estado` en `Asignacion`, y segundo factor en el login del `bff` (E1-HU-028, E1-HU-004, E4-HU-017)

**Resumen:** Tres adiciones al `bff` (una con espejo en `operacion`) que desbloquean dos tareas del panel interno, todas aditivas. (1) E8-T11: `GET /api/v1/clientes` → `listarClientes`, proyección de `catalogos.listarClientes` para poblar el selector de cliente al crear un viaje por Operación. (2) E8-T11: `Asignacion` gana `estado` (token de `EstadoViaje`) para afirmar `ASIGNADO` tras asignar sin que el consumidor lo infiera; se agrega en `operacion` y se proyecta al `bff` (espejo completo). (3) E8-T5: `CredencialesEntrada` del `bff` gana `segundo_factor` (TOTP), proyección del campo que ya existía en `identidad`.

**Contexto:** Dos solicitudes de `pf-web-frontend-internal` (E8-T11 el 2026-10-23, E8-T5 el 2026-10-26). Todas las decisiones de diseño están en DEC-101. Esta ola **re-aplica** el contenido que se publicó como `tracer.19` (PR #70), se revirtió (PR #72) para dejar entrar primero el fix de `refrescarSesion` (que tomó `tracer.19`), y se reintroduce sin cambios de forma salvo el número de ola.

Brecha 1 (clientes): el maestro ya vive en `catalogos` (`listarClientes`/`Cliente`/`PaginaClientes`), pero la regla de puerta única impide al frontend llamarlo directo. Se proyecta al `bff` como reenvío, mismo patrón que `listarUnidades`→`operacion` (tracer.18). Paginado por cursor; NO se proyecta el parámetro `ids` de `catalogos` (es la lectura por lote de `mensajeria`). DEC-026 #3 exige limitar la lista al alcance del `jefe_operativo` y DEC-101 añade que el `bff` devuelve SOLO clientes `activo`: ambos filtros los resuelve el servidor, no el frontend ni el schema; la forma del contrato no cambia (`PaginaClientes`/`Cliente`, espejo exacto de `catalogos`).

Brecha 2 (`estado` en `Asignacion`): `Asignacion` era el único miembro de la familia sin `estado`, cuando `ViajeResumen`/`ViajeInterno` ya lo traen. Se agrega como requerido en `operacion.Asignacion` (referencia al enum `EstadoViaje`) y se proyecta al `bff` como `string` token (el `bff` no replica el enum, igual que los otros schemas). Espejo completo sobre solo-`bff` para no crear la incoherencia "el `bff` afirma una forma que el dominio no tiene". Corrección registrada: la respuesta de `asignarRecursos` es `200`, no `201`.

Brecha 3 (segundo factor): `identidad.CredencialesEntrada.segundo_factor` ya existe (TOTP, `nullable`, opcional V1); el `bff` no lo tenía y su `additionalProperties: false` impedía enviarlo. Proyección pura, misma forma y semántica: el IdP (Keycloak) valida, el `bff` transporta (DEC-031/DEC-071). El `codigo` estable que distinguiría "segundo factor inválido" de "credenciales inválidas" en el 401 queda ABIERTO, delegado a identidad/Keycloak (DEC-101 #5): no se define un código que el IdP quizá no pueda emitir. No bloquea E8-T5 (el campo basta para capturar y enviar el TOTP).

Número de ola: `tracer.19` la tomó el fix de `refrescarSesion` (que entró a `-d` antes y revirtió esta ola), así que esta re-aplicación toma el siguiente libre, `tracer.20` (regla de versión §7; mismo caso de "la que no tagueó primero se corre"). `tracer.19` no estaba tagueado al momento de re-aplicar.

**Cambios:**
- `contracts/openapi/bff.yaml`: ruta `GET /api/v1/clientes` (`listarClientes` → `PaginaClientes`; 401/403); esquemas nuevos `Cliente`/`PaginaClientes` espejo de `catalogos`; `Asignacion.estado` (token `string`, requerido); `CredencialesEntrada.segundo_factor` (TOTP, `nullable`).
- `contracts/openapi/operacion.yaml`: `Asignacion.estado` (referencia a `EstadoViaje`, requerido).
- Clientes Go y TS regenerados (`make generate`): `bff.gen.go/ts`, `operacion.gen.go/ts`. `VERSION`, los ocho specs, el paquete TS y el encabezado de `INVENTARIO.md` a `0.1.0-tracer.20`.

**Compatibilidad:** aditivo. `make breaking-openapi` confirma los ocho specs compatibles con `tracer.19` (`bff` y `operacion` "cambió, compatible"; el resto solo bump de versión). `segundo_factor` es opcional/`nullable`; `Asignacion.estado` y la ruta de clientes son adiciones. Sin entrada en `rompimientos/`. `make lint-openapi`, `check-estados` y `check-registro` en verde; clientes Go compilan y pasan `go vet`.

**Archivos modificados:**
- `contracts/openapi/bff.yaml`, `contracts/openapi/operacion.yaml`, los otros seis specs y `_comunes.yaml` (solo `info.version`), `VERSION`, `contracts/events/INVENTARIO.md` (encabezado de ola)
- `packages/api-client-go/bff/bff.gen.go`, `packages/api-client-go/operacion/operacion.gen.go`, `packages/api-client-ts/src/openapi/bff.gen.ts`, `packages/api-client-ts/src/openapi/operacion.gen.ts`, `packages/api-client-ts/package.json`
- `CHANGELOG.md`

## 2026-10-23 [tracer.19] — `refrescarSesion` declarada pública en el contrato (alinea contrato con runtime)

**Resumen:** Se añade `security: []` a `refrescarSesion` en `identidad.yaml`, igual que ya lo tenía `emitirSesion`. Hasta ahora `refrescarSesion` heredaba el `security` global (`bearerCognito`), así que el contrato la declaraba protegida; pero el servidor de `pf-svc-identidad` la monta SIN middleware de auth (es pública, como `emitirSesion`), porque el refresh usa el refresh token del cuerpo, no un access token válido en el header. El contrato y el runtime se contradecían; esta ola los alinea.

**Contexto:** La brecha se detectó al unificar el passthrough del token en el `bff` (`pf-svc-bff` PR #29): al decidir qué aristas propagan el Bearer, se verificó contra el servidor que `refrescarSesion` es pública en runtime (`identidad.go`: `mux.HandleFunc` sin `protegido`) y que el contrato no lo reflejaba. El riesgo del desajuste es un consumidor generado desde el contrato que exija un `Authorization` para refrescar, justo cuando el access token suele estar vencido. ADR 26 trata el refresh como el punto de reevaluación de claims a partir del refresh token, no del access token.

Número de ola: `tracer.18` (proyección de asignación/roster al `bff`) es la última publicada en `-d`; no hay `19` tomada por tag ni por rama (verificado contra tags, `VERSION` y PRs abiertos), así que toma el siguiente libre, `tracer.19` (regla de versión de contratos §7).

**Cambios:**
- `contracts/openapi/identidad.yaml`: `refrescarSesion` gana `security: []` con comentario de por qué es pública. Ningún otro cambio de forma: rutas, parámetros, cuerpos y respuestas idénticos.
- `VERSION`, los ocho specs OpenAPI (`info.version`) y el encabezado de `INVENTARIO.md` a `0.1.0-tracer.19`.

**Compatibilidad:** aditivo/relajante. `breaking-openapi` confirma compatible con `tracer.18` (relajar `security` no rompe a ningún consumidor). Los tipos Go/TS generados NO cambian: `security` es metadata de la operación, no genera código; `check-reproducible` confirma que los artefactos generados coinciden byte a byte. `check-tags`, `check-registro` y `contract-tests` en verde.

**Archivos modificados:**
- `contracts/openapi/identidad.yaml` y los otros siete specs + `_comunes.yaml` (solo `info.version`), `VERSION`, `contracts/events/INVENTARIO.md` (encabezado de ola)
- `packages/api-client-ts/package.json` (`version`)
- `CHANGELOG.md`

## 2026-10-22 [tracer.18] — proyectar asignación de escolta y roster de unidades al `bff` (E8-T10, E1-HU-004)

**Resumen:** Se proyectan al `bff` dos capacidades que ya existían en `operacion` y no estaban expuestas por la puerta única del frontend: asignar la escolta a un viaje (`POST /api/v1/viajes/{id}/asignacion` → `asignarRecursos`) y listar el roster de unidades (`GET /api/v1/unidades` → `listarUnidades`). Es una proyección espejo: mismos verbos, rutas y esquemas que `operacion`, reenviados por el `bff` con sus guardas de alcance/rol, sin lógica de dominio nueva.

**Contexto:** La brecha la reportó `pf-web-frontend-internal` desde E8-T10 (satisface `E1-HU-004`), que hoy opera contra mocks. El frontend consume sólo el contrato del `bff` (regla de puerta única); `asignarRecursos`/`listarUnidades` existían en `operacion` desde olas previas pero no estaban proyectadas, así que el frontend no podía usarlas contra backend real. La reserva atómica (o todas las unidades o ninguna), la transición `APROBADO → ASIGNADO` (DEC-026) y la aptitud informativa que no gatea (DEC-055, ADR 31) viven en `operacion`; el `bff` sólo reenvía.

Dos decisiones cerradas con el consumidor antes de publicar: (1) la respuesta de asignar es `Asignacion { viaje_id, unidades: UnidadAsignada[] }` —proyección fiel, con aptitud informativa por átomo—, no `ViajeDetalle`; el frontend refresca el viaje invalidando la query del detalle (segundo GET barato), no pidiendo recomposición al `bff`. (2) el 409 de asignar usa el único código de rechazo del dominio, `recurso_no_disponible`, que incluye la carrera contra otro jefe operativo; el dominio NO distingue "en conflicto" de "sin disponibles" (la distinción fina se escaló a Operación como propuesta aparte, no bloquea E8-T10). Se conserva el nombre espejo `asignarRecursos` (no `asignarEscolta`) por la convención de proyección del `bff`. Reasignar (`reasignarRecursos`, PATCH) queda fuera de alcance: no lo necesita E8-T10.

Número de ola: `tracer.17` (familia de emergencia, E7) es la última publicada en `-d`; no hay ola `18` tomada por tag ni por rama (verificado contra tags y `VERSION`), así que toma el siguiente libre, `tracer.18` (regla de versión de contratos §7).

**Cambios:**
- `contracts/openapi/bff.yaml`: rutas `POST /api/v1/viajes/{id}/asignacion` (`asignarRecursos` → `Asignacion`; 400/401/403; 409 con `codigo` `recurso_no_disponible`) y `GET /api/v1/unidades` (`listarUnidades` → `PaginaUnidades`; 401/403). Esquemas nuevos espejo de `operacion`: `AsignacionEntrada`, `Asignacion`, `UnidadAsignada`, `AptitudRecurso`, `Unidad`, `PaginaUnidades`.
- Clientes Go y TS regenerados (`make generate`). `VERSION`, los ocho specs OpenAPI y el encabezado de `INVENTARIO.md` a `0.1.0-tracer.18`.

**Compatibilidad:** aditivo. `make breaking-openapi` confirma los ocho specs compatibles con `tracer.17` (`bff` "cambió, compatible"; el resto solo bump de versión). Sin entrada en `rompimientos/`. `make lint-openapi`, `make check-estados` y `make check-registro` en verde; clientes Go compilan y pasan `go vet`.

**Archivos modificados:**
- `contracts/openapi/bff.yaml`, los otros siete specs y `_comunes.yaml` (solo `info.version`), `VERSION`, `contracts/events/INVENTARIO.md` (encabezado de ola)
- `packages/api-client-go/bff/bff.gen.go`, `packages/api-client-ts/src/openapi/bff.gen.ts`
- `CHANGELOG.md`

## 2026-10-22 [tracer.16] — tipo interno de incidencia en la lectura y auditoría de la descarga del expediente (AI27-59, AI27-80)

**Resumen:** Dos adiciones del equipo backend para cerrar el sprint, ambas en `operacion`+`bff`. (1) AI27-59: `ViajeDetalle` gana `incidencias_activas` con el `tipo_interno` de cada incidencia abierta, para que `bff` mapee la categoría curada del cliente (DEC-006); hasta ahora `ViajeDetalle` solo exponía `condiciones_activas` sin el tipo. (2) AI27-80: la descarga del expediente deja su rastro de auditoría, modelada como el comando `registrarDescargaViaje` en `operacion` que `bff` invoca al servir `descargarViaje`.

**Contexto:** Las dos brechas las reportó el equipo backend desde E2-T3 (AI27-59) y E6-T3 (AI27-80). Ambas verificadas ausentes en `tracer.14`.

AI27-59 es aditivo puro: el dato ya se persiste en `viajes.condicion_viaje` (`tipo_interno`, AI27-14) y `op_viajes` ya tiene `SELECT/INSERT/UPDATE` sobre esa tabla, así que exponerlo no cambia permisos ni captura. Se eligió embeber `incidencias_activas` en `ViajeDetalle` (no un `listarIncidencias` aparte) para evitar un segundo viaje de red. Schema nuevo `IncidenciaActiva`: vista reducida de `Incidencia` (sin `viaje_id` ni `resuelta_en`) porque va embebida en el viaje leído. `condiciones_activas` se conserva sin cambios. `tipo_interno` es consumo interno de `bff`; el curado para el cliente lo hace `bff`, nunca el contrato.

AI27-80 NO necesita ADR. El rastro lo escribe el interceptor de auditoría en la transacción de `operacion` con el rol dueño `op_auditoria` (que ya tiene INSERT por diseño), no un GRANT a `op_viajes`. La única excepción de GRANT cruzado del sistema (la de `op_asignacion`, gobernada por ADR 33) no se toca. Se modela como `POST /api/v1/viajes/{id}/descargas` → `registrarDescargaViaje` en `operacion`, porque deja un efecto persistente: `bff` conserva su GET público `descargarViaje` sin ensuciarlo con una escritura oculta. La redacción de la auditoría en `descargarViaje` sigue la ya usada por `descargarAdjunto` (E6-T4).

Número de ola: `tracer.15` (escritura de `fecha_hora_servicio`, E1-HU-003) entró a `-d` antes que esta ola. Esta rama se rebasó sobre ese `-d` y confirmó que `tracer.16` seguía libre antes de publicar (regla de versión §7; mismo caso que `tracer.5/6` y `7/8`). El rebase solo tocó `VERSION`, los ocho `info.version`, `package.json` y el orden del CHANGELOG; las adiciones de ambas olas a `operacion.yaml`/`bff.yaml` están en zonas distintas y coexisten sin conflicto semántico.

**Cambios:**
- `contracts/openapi/operacion.yaml`: `ViajeDetalle.incidencias_activas` (opcional) y schema nuevo `IncidenciaActiva`. Ruta `POST /api/v1/viajes/{id}/descargas` (`registrarDescargaViaje` → `Viaje`, errores 401/403/404).
- `contracts/openapi/bff.yaml`: la descripción de `descargarViaje` declara que cada descarga deja auditoría escrita por `operacion` vía `registrarDescargaViaje`. Sin cambio de superficie ni de schema en `bff`.
- Clientes Go y TS regenerados (`make generate`). `VERSION`, los ocho specs OpenAPI y el paquete TS a `0.1.0-tracer.16`.

**Compatibilidad:** aditivo. `make breaking-openapi` confirma los ocho specs compatibles con `tracer.15` (operacion y bff "cambió, compatible"; el resto solo bump de versión). Sin entrada en `rompimientos/`. `make lint-openapi` y `make check-estados` en verde; clientes Go compilan y pasan `go vet`.

**Archivos modificados:**
- `contracts/openapi/operacion.yaml`, `contracts/openapi/bff.yaml`, los otros seis specs (solo `info.version`), `VERSION`
- `packages/api-client-go/operacion/operacion.gen.go`, `packages/api-client-ts/src/openapi/operacion.gen.ts`, `packages/api-client-ts/src/openapi/bff.gen.ts`, `packages/api-client-ts/package.json`
- `CHANGELOG.md`

Nota: `packages/api-client-go/bff/bff.gen.go` no cambia; `oapi-codegen` no emite las descripciones de operación en el cliente Go, y el único cambio de `bff.yaml` fue la descripción de `descargarViaje`. El TS sí la refleja.

## 2026-10-22 [tracer.15] — escritura de `fecha_hora_servicio` sobre un viaje existente (E1-HU-003)

**Resumen:** Se agrega una operación de escritura de `fecha_hora_servicio` sobre un `viaje` ya creado, hasta ahora ausente: el contrato sólo permitía leer el campo (`ViajeInterno`) y escribirlo al crear (`CrearViajeEntrada`). El `Jefe Operativo` no puede aprobar una solicitud si falta la `fecha_hora_servicio` (guarda `fecha_hora_servicio_definida` de `SOLICITADO → APROBADO`, DEC-010 #2); si el cliente no la puso al crear, debía poder completarla antes de aprobar, y no existía ruta para hacerlo. Se publica `completarFechaHora` en `operacion` y su reenvío en `bff`, como `PATCH /api/v1/viajes/{id}/fecha-hora`.

**Contexto:** La brecha la reportó el equipo de `pf-web-frontend-internal` desde E8-T9 (satisface `E1-HU-003`), que hoy opera contra un `mock` MSW. El endpoint es el espejo exacto de `fijarEta` (ADR 20): escribe un campo suelto del viaje, NO es una transición de estado, y sólo exige que el viaje no esté en un estado terminal. Por eso su 409 reutiliza el `codigo` `viaje_en_estado_terminal` y NO `transicion_no_permitida` (ese código pertenece sólo a `transicionarViaje`, que valida contra el grafo). Decidido con el PO: la escritura se permite en cualquier estado no terminal (no sólo `SOLICITADO`); el esquema de entrada se llama `FechaHoraEntrada` para que el alias del frontend quede 1:1. A diferencia de `fijarEta`, el nuevo endpoint SÍ declara `404` en el spec (un id inexistente es un caso real del flujo de edición; `fijarEta` lo omite, desajuste spec↔código preexistente que no se replica). `completarFechaHora` devuelve `Viaje` en `operacion` y `ViajeDetalle` recompuesto en `bff`, igual que `fijarEta`, para refrescar el detalle sin un segundo GET. Número de ola: `tracer.14` es la última publicada en `-d` y no hay ola `15` tomada por tag ni por rama (verificado contra tags y `VERSION`), así que toma el siguiente libre, `tracer.15` (regla de versión de contratos §7).

**Cambios:**
- `contracts/openapi/operacion.yaml`: ruta `PATCH /api/v1/viajes/{id}/fecha-hora` (`completarFechaHora` → `Viaje`, errores 400/401/403/404/409 con `codigo` `viaje_en_estado_terminal`). Schema nuevo `FechaHoraEntrada` (`fecha_hora_servicio` requerido, `MarcaTiempo`).
- `contracts/openapi/bff.yaml`: mismo path, reenvía a `operacion.completarFechaHora`, `200` → `ViajeDetalle`. Schema nuevo `FechaHoraEntrada` espejo del de `operacion`.
- Clientes Go y TS regenerados (`make generate`). `VERSION`, los ocho specs OpenAPI y el paquete TS a `0.1.0-tracer.15`.

**Compatibilidad:** aditivo. `make breaking-openapi` confirma los ocho specs compatibles con `tracer.14` (operacion y bff "cambió, compatible"; el resto solo bump de versión). Sin entrada en `rompimientos/`. `make verify`, `make lint-openapi` y `make check-estados` en verde; clientes Go compilan y pasan `go vet`.

**Archivos modificados:**
- `contracts/openapi/operacion.yaml`, `contracts/openapi/bff.yaml`, los otros seis specs (solo `info.version`), `VERSION`
- `packages/api-client-go/bff/bff.gen.go`, `packages/api-client-go/operacion/operacion.gen.go`, `packages/api-client-ts/src/openapi/bff.gen.ts`, `packages/api-client-ts/src/openapi/operacion.gen.ts`, `packages/api-client-ts/package.json`
- `CHANGELOG.md`

## 2026-10-21 [tracer.14] — catch-up de la colección de bandeja en `mensajeria` (M3)

**Resumen:** `listarTrabajoBandeja` deja de ser un listado paginado genérico y se vuelve el bootstrap/catch-up de la colección de bandeja que ADR 28 exige. Devuelve la `revision` monotónica de la colección (cursor de dominio, ADR 28 §3), acepta `desde_revision` para pedir solo los cambios posteriores, y responde `409 stream_resync_required` cuando esa revisión quedó fuera de la ventana retenida (ADR 28 §5). Es el mismo patrón que la conversación ya tenía (`obtenerConversacion` → `ultima_secuencia`, `listarMensajes?despues_de=`), trasladado del agregado "mensajes de una conversación" al agregado "conversaciones de una bandeja".

**Contexto:** El catch-up de bandeja (M3) estaba declarado fuera de alcance desde `tracer.7` ("bootstrap/catch-up de la colección de bandeja… rutas aún sin congelar") y no entró en ninguna ola 8–13 (verificado contra el CHANGELOG y el `mensajeria.yaml` de `tracer.13`). El protocolo ya estaba decidido en ADR 28; solo faltaba plasmarlo en el contrato. No requiere decisión de producto nueva. Se modela como agregado propio (`TrabajoBandeja`, no `PaginaConversaciones`) porque la bandeja tiene una revisión de colección que el listado por alcance (`listarConversaciones`) no tiene; meter `revision` en `PaginaConversaciones` habría obligado a `listarConversaciones` a declarar un cursor que no le corresponde. `listarConversaciones` no cambia. Número de ola: `tracer.13` es la última publicada en `-d` y no hay `14` tomada por tag ni por rama (verificado), así que esta toma el siguiente libre, `tracer.14` (regla de versión de contratos §7).

**Cambios:**
- `contracts/openapi/mensajeria.yaml`: `listarTrabajoBandeja` gana el parámetro opcional `desde_revision`, la respuesta `409 ResyncRequerido` (`codigo` `stream_resync_required`) y cambia su 200 de `PaginaConversaciones` a `TrabajoBandeja`. Schemas nuevos: `RevisionBandeja` (int64 monotónico de colección) y `TrabajoBandeja` (`items`, `revision`, `cursor_siguiente`). Respuesta reutilizable nueva `ResyncRequerido`.
- Clientes Go y TS regenerados (`make generate`). `VERSION`, los ocho specs OpenAPI y el paquete TS a `0.1.0-tracer.14`.

**Compatibilidad:** aditivo. `make breaking-openapi` confirma los ocho specs compatibles con `tracer.13` (mensajeria "cambió, compatible": el 200 pasa a un superconjunto, el parámetro y el 409 son nuevos; el resto solo bump de versión). Sin entrada en `rompimientos/`. `make lint-openapi` y `make check-estados` en verde; clientes Go compilan.

**Archivos modificados:**
- `contracts/openapi/mensajeria.yaml`, los otros siete specs (solo `info.version`), `VERSION`
- `packages/api-client-go/mensajeria/mensajeria.gen.go`, `packages/api-client-ts/src/openapi/mensajeria.gen.ts`, `packages/api-client-ts/package.json`
- `CHANGELOG.md`

## 2026-10-21 [tracer.13] — superficie interna de avance del viaje en `bff` (E8-T8)

**Resumen:** Se amplía el contrato de `bff` con la superficie interna de avance del viaje que pide el frontend interno para la pantalla de detalle (E8-T8 / `E1-HU-005`), hasta ahora ausente: el frontend habla sólo con `bff` y la lectura publicada (`seguirViaje`) es la vista curada para cliente, sin `estado` canónico ni condiciones, así que no sirve para derivar acciones desde la máquina de estados. Se agregan tres reenvíos a `operacion`: leer el detalle interno con estado canónico, registrar una transición y fijar el ETA manual.

**Contexto:** Las tres piezas ya existen en `operacion.yaml` (`obtenerViaje` → `ViajeDetalle`, `transicionarViaje`, `fijarEta`), marcado "Consumido por `bff`, nunca por el frontend directo"; el frontend no puede llamarlo. La brecha quedó fuera de olas previas del tracer (handoff), no es un error de diseño. Los schemas nuevos de `bff` son espejo de las formas de `operacion` con los mismos nombres (`ViajeDetalle`, `TransicionEntrada`, `EtaEntrada`, `CondicionAbierta`), para que el consumidor migre por cambio de importación, no por reescritura. El `estado` se expone como token `string` igual que `ViajeResumen`: el enum `EstadoViaje` vive y se valida en `operacion`/`contracts/estados` (gate `check-estados`), el `bff` no lo replica para no crear una segunda fuente de verdad sin ese check. El 200 de transición y ETA devuelve `ViajeDetalle` para refrescar la vista sin un segundo GET. Número de ola: `tracer.12` es la última publicada en `-d` y no hay ola `13` tomada por tag ni por rama de trabajo (verificado contra tags remotos y `VERSION` de cada rama `feat/*`), así que esta toma el siguiente libre, `tracer.13` (regla de versión de contratos §7).

**Cambios:**
- `contracts/openapi/bff.yaml`: rutas `GET /api/v1/viajes/{id}/detalle` (`obtenerViajeInterno` → `ViajeDetalle`), `POST /api/v1/viajes/{id}/transiciones` (`transicionarViaje`, 409 con `codigo` `transicion_no_permitida`) y `PATCH /api/v1/viajes/{id}/eta` (`fijarEta`, 409 con `codigo` `viaje_en_estado_terminal`). Schemas nuevos: `ViajeDetalle`, `ViajeInterno`, `CondicionAbierta`, `TransicionEntrada`, `EtaEntrada`. Reutiliza `Id`, `MarcaTiempo` y las respuestas de error de `_comunes.yaml`.
- Clientes Go y TS regenerados (`make generate`). `VERSION`, los ocho specs OpenAPI y el paquete TS a `0.1.0-tracer.13`.

**Compatibilidad:** aditivo. `make breaking-openapi` confirma los ocho specs compatibles con `tracer.12` (bff "cambió, compatible"; el resto solo bump de versión). Sin entrada en `rompimientos/`. `make lint-openapi`, `make check-estados` y `go build`/`go vet` en verde.

**Archivos modificados:**
- `contracts/openapi/bff.yaml`, los otros siete specs (solo `info.version`), `VERSION`
- `packages/api-client-go/bff/bff.gen.go`, `packages/api-client-ts/src/openapi/bff.gen.ts`, `packages/api-client-ts/package.json`
- `CHANGELOG.md`

## 2026-10-19 [tracer.12] — superficie de adjuntos/evidencia de `operacion` (E6-T4)

**Resumen:** Se agrega al contrato de `operacion` la superficie de adjuntos/evidencia del viaje (E6-T4 / `E6-HU-027`), hasta ahora ausente: el schema `bitacora` tenía un `TODO` de adjuntos y la historia técnica estaba bloqueada por "contrato primero". Se publican tres operaciones bajo `/api/v1/viajes/{id}/adjuntos` siguiendo el patrón ya contratado para `mensajeria` (intención de subida con URL de vida corta; los bytes nunca pasan por el servicio).

**Contexto:** E6-T4 pide un módulo de adjuntos en `operacion` (schema `bitacora`), con metadatos en Postgres y bytes en el almacenamiento de objetos (propuesta ADR 32: MinIO). La forma se deriva del patrón ya contratado en `mensajeria.yaml` (`crearIntencionSubida` → `IntencionSubida`), adaptado al viaje: clave de objeto alcanzada por tenant/viaje, estado de escaneo antivirus, y acceso auditado (E1-T7, DEC-040: cero adjuntos no bloquea el cierre). Esto desbloquea E6-T4 por el lado del contrato; la implementación (tabla `adjunto_viaje`, adaptador de object storage) sigue pendiente y depende de que ADR 32 fije el almacenamiento. Número de ola: `tracer.11` es la última publicada en `-d`, así que esta toma el siguiente libre, `tracer.12` (regla de versión de contratos §7).

**Cambios:**
- `contracts/openapi/operacion.yaml`: tag `adjuntos` y rutas `GET /api/v1/viajes/{id}/adjuntos` (listar metadatos), `POST /api/v1/viajes/{id}/adjuntos/intenciones-subida` (autorización de subida de vida corta) y `GET /api/v1/viajes/{id}/adjuntos/{aid}/descarga` (autorización de descarga de vida corta, auditada). Schemas nuevos: `Adjunto`, `PaginaAdjuntos`, `IntencionSubidaAdjuntoEntrada`, `IntencionSubidaAdjunto`, `DescargaAdjunto`. Reutiliza `Id`, `MarcaTiempo` y las respuestas de error de `_comunes.yaml`.
- Clientes Go y TS regenerados (`make generate`). `VERSION`, los ocho specs OpenAPI y el paquete TS a `0.1.0-tracer.12`.

**Compatibilidad:** aditivo. `make breaking-openapi` confirma los ocho specs compatibles con `tracer.11` (operacion "sin romper", el resto sin cambios). Sin entrada en `rompimientos/`. `make verify` y `make generate` reproducibles en verde.

**Archivos modificados:**
- `contracts/openapi/operacion.yaml`, los otros siete specs (solo `info.version`), `VERSION`
- `packages/api-client-go/operacion/operacion.gen.go`, `packages/api-client-ts/src/openapi/operacion.gen.ts`, `packages/api-client-ts/package.json`
- `CHANGELOG.md`

## 2026-10-19 [tracer.11] — superficie de gobierno de `identidad` (sujetos y roles)

**Resumen:** Se publica la superficie HTTP de administración de usuarios y roles de `identidad` (E4-T6), hasta ahora ausente del contrato (brecha G-2): el backend de gobierno estaba listo pero no podía exponerse ni pasar al front porque no existían tipos a los que pegarse. Se agregan las rutas bajo `/api/v1/sujetos` y los dos eventos de ciclo de vida que faltaban, `sujeto.creado` y `sujeto.reactivado`.

**Contexto:** `identidad` es dueño del gobierno de sujetos y roles; el servicio compromete cada cambio en local (estado + traza + outbox) y sincroniza el IdP después (DEC-085, local manda). El contrato publicado (`tracer.9`) solo tenía la superficie de sesión. La forma de las operaciones y de los eventos se deriva del backend ya implementado (`pf-svc-identidad/internal/gobierno`), no se inventa. El payload de `sujeto.creado`/`sujeto.reactivado` toma como precedente `sujeto.desactivado`/`rol.asignado` (agregado + tenant + marca de tiempo; `creado` suma el `rol` inicial). Número de ola: `tracer.10` ya está tomado por la marca de frescura de `reportes` en `-d`/`-q`, así que esta ola toma el siguiente libre, `tracer.11` (regla de versión de contratos §7).

**Cambios:**
- `contracts/openapi/identidad.yaml`: tag `gobierno` y rutas `POST /api/v1/sujetos` (alta con rol), `GET /api/v1/sujetos/{id}` (detalle), `DELETE /api/v1/sujetos/{id}` (desactivar), `POST /api/v1/sujetos/{id}/reactivacion`, `GET /api/v1/sujetos/{id}/historial` (traza paginada por cursor) y `PUT /api/v1/sujetos/{id}/rol` (asignar inicial o reemplazar). Schemas nuevos: `AltaSujetoEntrada`, `Sujeto`, `SujetoDetalle`, `AsignacionRolEntrada`, `CambioAdministrativo`, `PaginaHistorial`. Reutiliza `Rol`, `Id`, `Cursor`, `MarcaTiempo` y las respuestas de error de `_comunes.yaml`.
- `contracts/events/ai27/eventos/v1/sujeto.proto`: mensajes `SujetoCreado` (con `rol`) y `SujetoReactivado`.
- `contracts/events/registro.tipos.yaml` e `INVENTARIO.md`: filas `sujeto.creado` y `sujeto.reactivado` (productor `identidad`, consumidores `catalogos`/`mensajeria`/`reportes`, agregado `sujeto_id`, amplia). El registro pasa de 26 a 28 tipos.
- Clientes Go y TS regenerados (`make generate`). `VERSION`, los ocho specs OpenAPI y el paquete TS a `0.1.0-tracer.11`.

**Compatibilidad:** aditivo. `make breaking-openapi` confirma los ocho specs compatibles con `tracer.9`; `buf breaking` de eventos compatible con `pf-contracts-m`. Sin entrada en `rompimientos/`. `make verify` y `make generate` reproducibles en verde.

**Archivos modificados:**
- `VERSION`
- `contracts/openapi/identidad.yaml`
- `contracts/openapi/_comunes.yaml`, `bff.yaml`, `catalogos.yaml`, `mensajeria.yaml`, `operacion.yaml`, `realtime.yaml`, `reportes.yaml` (solo bump de `info.version`)
- `contracts/events/ai27/eventos/v1/sujeto.proto`
- `contracts/events/registro.tipos.yaml`, `contracts/events/INVENTARIO.md`
- `packages/api-client-go/identidad/identidad.gen.go`
- `packages/api-client-go/eventos/ai27/eventos/v1/sujeto.pb.go`
- `packages/api-client-go/registro/registro.gen.go`
- `packages/api-client-ts/src/openapi/identidad.gen.ts`
- `packages/api-client-ts/src/eventos/ai27/eventos/v1/sujeto_pb.ts`
- `packages/api-client-ts/src/registro/registro.gen.ts`
- `packages/api-client-ts/package.json`


## 2026-10-16 [tracer.10] — marca de frescura en las lecturas de `reportes`

**Resumen:** Se agrega la marca de frescura a las dos respuestas de lectura de `reportes` (`ReporteViajes` y `ReporteEstados`): `proyeccion_al` (instante hasta el que la proyección aplicó eventos) y `stale` (booleano de obsolescencia contra el techo del servicio). Es la ola que destraba las lecturas HTTP de E6 (E6-T2 dashboard), que estaban bloqueadas por R3: una proyección por eventos puede ir atrasada y la respuesta debe declararlo.

**Contexto:** `reportes` es un modelo de lectura por eventos (ADR 18). Su arquitectura obliga a que "todo reporte devuelva la marca de frescura de las proyecciones que usó" (`reportes.md` (i)): sin ella, un reporte congelado por un consumo detenido se ve idéntico a un periodo tranquilo. El audit lo dejaba pendiente de congelar (compuerta G3). El techo de frescura es configuración del servicio, no del contrato: el contrato solo expone el booleano `stale` ya resuelto. Variante elegida con el Lead: instante + bandera, no segundos de retraso derivables.

**Cambios:**
- `contracts/openapi/reportes.yaml`: `ReporteViajes` y `ReporteEstados` suman `proyeccion_al` (`MarcaTiempo`, nullable) y `stale` (boolean), ambos **opcionales** (no entran a `required`). El servicio los llena siempre; `proyeccion_al` es null solo si la proyección aún no aplicó ningún evento.
- Clientes Go y TS de `reportes` regenerados (`make generate`): `ProyeccionAl *MarcaTiempo`, `Stale *bool` en ambos schemas.
- `VERSION`, los ocho specs OpenAPI y el paquete TS a `0.1.0-tracer.10` (solo `reportes` cambió de forma; los demás suben de número porque el tag versiona el paquete completo).

**Compatibilidad:** aditivo. `make breaking-openapi` confirma los ocho specs compatibles con `tracer.9`. Sin entrada en `rompimientos/`. `make verify` y `make generate` reproducibles en verde.

**Archivos modificados:**
- `VERSION`
- `contracts/openapi/reportes.yaml`
- `contracts/openapi/_comunes.yaml`, `bff.yaml`, `catalogos.yaml`, `identidad.yaml`, `mensajeria.yaml`, `operacion.yaml`, `realtime.yaml` (solo bump de `info.version`)
- `packages/api-client-go/reportes/reportes.gen.go`
- `packages/api-client-ts/src/openapi/reportes.gen.ts`
- `packages/api-client-ts/package.json`

## 2026-10-14 [tracer.9] — superficie SSE mínima de `realtime`

**Resumen:** Se publica `contracts/openapi/realtime.yaml` con la parte CONGELADA de la superficie SSE de `realtime` (DEC-090): la operación `GET /api/v1/stream` y la respuesta `409 stream_resync_required`. Es la ola que destraba el scaffold de `realtime` (prompt 08) para montar la ruta del stream contra un contrato real.

**Contexto:** camino 2 acordado con el Lead (contrato SSE antes del scaffold). Al medir contra ADR 28 y `realtime.md` (f), solo `GET /api/v1/stream` y el `409` están congelados; el resto del protocolo SSE y la emergencia de mensajería siguen pendientes de congelar en la arquitectura (DEC-090). No se contrata lo pendiente.

**Cambios:**
- `contracts/openapi/realtime.yaml` (nuevo): `GET /api/v1/stream` (SSE, sin `?canales`, `Last-Event-ID` opcional, cabeceras `Cache-Control: no-cache` y `X-Accel-Buffering: no`, respuesta 200 `text/event-stream`), y `409` con `codigo` de máquina `stream_resync_required`.
- Tooling: `realtime` entra a `generar.sh`, `breaking-openapi.sh`, `lint-openapi`, `check-tags.sh` y al consumidor limpio de `contract-tests.sh`.
- `VERSION`, los siete specs previos y el paquete TS a `0.1.0-tracer.9`.

**Compatibilidad:** aditivo. `make breaking-openapi` compatible con `tracer.8` en los siete specs previos; `realtime` es spec nuevo sin línea base. `buf breaking` de eventos compatible con `tracer.8` (esta ola no cambia eventos). Sin entrada en `rompimientos/`.

**Fuera de esta ola, por pendiente declarado (no inventado):**
- `GET /api/v1/conexiones`: solo mencionada en `realtime.md` (f), sin esquema.
- La codificación concreta del `id` SSE / `Last-Event-ID`: la fuente la deja "en el contrato pendiente". OpenAPI describe la operación HTTP, no los frames SSE.
- Eventos de control de línea (`stream.stale`, anuncio de heartbeat): viven en los frames, pendientes (ADR 28 §6).
- Emergencia de mensajería: sus esquemas y nombres no están congelados (`mensajeria.md` (l), ADR 21, E7). Espera una ola futura.


## 2026-10-14 Sprint 3: superficie de catálogos, estadías y descarga

**Resumen:** Se agrega la superficie contractual (OpenAPI) de cinco historias
técnicas del Sprint 3: custodios versionados (AI27-74), contratos/SLA versionados
(AI27-76) y catálogos de tipo (AI27-75) en `catalogos`; estadías (AI27-14) en
`operacion`; y descarga del expediente de un viaje (AI27-80) en `bff`. Todo
aditivo. Rama `feat/contract-changes-for-sprint`, sobre `tracer.7`.

**Contexto:** el cierre de la ola —bump de `VERSION` a la siguiente prerelease
(p. ej. `tracer.8`), `info.version` de los specs y manifiesto— es un paso aparte;
**esta entrada aún no corresponde a un tag publicado** (de ahí `[sin publicar]`).
Decisiones base: ADR 31, ADR 5/DEC-017, DEC-055, DEC-022 #4/DEC-025, DEC-013/
DEC-038, DEC-009/DEC-039, DEC-022 #7/DEC-023; propiedades P1/P8/P17.

**Cambios:**
- `catalogos.yaml` — **AI27-74 (E5-T2):** `Custodio` suma `version`,
  `vigencia_desde`/`vigencia_hasta` y `usuario_id` (referencia a `identidad` por
  identificador, no FK — P1), todos opcionales; `listarCustodios` acepta `ids`
  (lote); rutas nuevas `GET /custodios/{id}?a_fecha`, `POST /custodios`,
  `PATCH /custodios/{id}`; esquemas `CustodioEntrada`/`CustodioCambios`.
- `catalogos.yaml` — **AI27-76 (E5-T4):** `version` opcional en `Contrato` y
  `Sla`; rutas nuevas `POST`/`PATCH /contratos` y `/sla`; esquemas
  `ContratoEntrada`/`ContratoCambios`/`SlaEntrada`/`SlaCambios`. Informativos en
  V1 (DEC-022 #4/DEC-025): no condicionan ningún flujo de E1.
- `catalogos.yaml` — **AI27-75 (E5-T3):** recurso único parametrizado
  `GET`/`POST /catalogos-tipo/{tipo}` y `PATCH /catalogos-tipo/{tipo}/{id}`; tag
  `catalogos-tipo`; `TipoCatalogo` (`tipos_servicio`, `lineas_transporte`,
  `tipos_unidad`, `tipos_custodia`, `zonas_riesgo`), `ValorCatalogo` y entrada/
  cambios/página. `zonas_riesgo` solo como lista (sin geometría, DEC-017);
  desactivar = `PATCH estado: inactivo`.
- `operacion.yaml` — **AI27-14 (E1-T6):** sub-recurso de estadías
  `GET`/`POST /viajes/{id}/estadias` y `PATCH /viajes/{id}/estadias/{eid}`
  (409 `estadia_ya_cerrada`); tag `estadias`; `MotivoEstadia`,
  `EjeAutorizacionEstadia`, `Estadia` (inicio + cierre), entrada/cierre/página.
  Sin clasificación `prolongada` ni umbral (DEC-038). **No** toca
  `contracts/estados/`: `EstadoViaje` intacto.
- `bff.yaml` — **AI27-80 (E6-T3):** `GET /viajes/{id}/descarga` (`descargarViaje`,
  solo interno); tag `descarga`; `DescargaViaje` + `FichaTecnicaDescarga` +
  `EntradaBitacoraDescarga` + `RegistroAuditoriaDescarga`. Un solo viaje (sin
  lote, DEC-023); sin cuenta espejo ni `clave_amago` (DEC-009/039).
- Clientes Go y TS de `catalogos`, `operacion` y `bff` regenerados desde las
  fuentes anteriores.

**Compatibilidad:** aditivo (campos opcionales, rutas y esquemas nuevos). Sin
entrada en `rompimientos/`. `redocly lint` en verde para los tres specs. El gate
completo (`check-reproducible`, `breaking-openapi`, `buf breaking`,
`contract-tests`) queda **pendiente de CI**. No se tocaron eventos ni estados.

**Archivos:**
- `contracts/openapi/catalogos.yaml`,
  `packages/api-client-go/catalogos/catalogos.gen.go`,
  `packages/api-client-ts/src/openapi/catalogos.gen.ts`
- `contracts/openapi/operacion.yaml`,
  `packages/api-client-go/operacion/operacion.gen.go`,
  `packages/api-client-ts/src/openapi/operacion.gen.ts`
- `contracts/openapi/bff.yaml`,
  `packages/api-client-go/bff/bff.gen.go`,
  `packages/api-client-ts/src/openapi/bff.gen.ts`

## 2026-10-14 [tracer.7] — ola contractual 2: conversación de `mensajeria`

**Resumen:** Se publica la superficie que destraba el scaffold de
`pf-svc-mensajeria` (prompt 07): su spec OpenAPI, los eventos de conversación
sobre la superficie restringida, el sobre vivo con audiencia explícita, los
eventos de sujeto/RBAC de `identidad` y la lectura por lote de clientes en
`catalogos`. Es la ola que DEC-065 llamaba `tracer.5` (renumerada por DEC-087).

**Contexto:** el Lead decidió el 2026-10-14 partir la ola 2: conversación en
`tracer.7`; bootstrap/catch-up de bandeja y emergencia en `tracer.8`, porque la
arquitectura todavía no congela sus rutas ni nombres (mensajeria.md (f), (l)).
También decidió un sobre aparte para el tema restringido (no ampliar `Sobre`) y
que M6 (eventos de `identidad`) y la lectura por lote de `catalogos` entren aquí.

**Cambios:**
- `contracts/openapi/mensajeria.yaml` (nuevo): bandeja/trabajo, conversaciones,
  mensajes con `antes_de`/`despues_de` y envío idempotente por
  `client_message_id`, reclamo/liberación/transferencia con versión esperada
  (409 `conflicto_version_reclamo`), recibos, atendida, intención de subida de
  adjuntos y auditoría. Sin plantillas (DEC-023).
- `contracts/events/.../sobre_vivo.proto` (nuevo): `SobreVivo` con
  `cursor_dominio`, `audience_version` y `target_sujeto_ids` (ADR 28 §4).
- `contracts/events/.../conversacion.proto` (nuevo): `conversacion.abierta`,
  `.enrutada`, `.reclamada`, `.liberada`, `.transferida`, `.atendida`,
  `.cerrada`; `mensaje.creado`; `recibo.entregado`/`.leido`;
  `membresia.cambiada`. Sensibilidad **restringida**.
- `contracts/events/.../sujeto.proto` (nuevo): `sujeto.desactivado`,
  `rol.asignado`, `rol.revocado` de `identidad`. Superficie amplia.
- `catalogos.yaml`: `listarClientes` acepta `ids` (lectura por lote), mismo
  patrón que `listarVehiculos`. Aditivo.
- Registro e `INVENTARIO.md`: 14 tipos nuevos; `mensajeria` pasa a consumir
  `catalogo.actualizado`.
- Tooling: `mensajeria` entra a la lista de servicios de `generar.sh`,
  `breaking-openapi.sh`, `lint-openapi`, `check-tags.sh` y al consumidor limpio
  de `contract-tests.sh` (con aserciones de valor sobre sensibilidad);
  `check-registro` reconoce `SobreVivo` como envoltura.
- `VERSION`, los seis specs y el paquete TS a `0.1.0-tracer.7`.

**Compatibilidad:** aditivo. `make breaking-openapi` compatible con `tracer.6`
en los seis specs; `buf breaking` contra el tag `v0.1.0-tracer.6` compatible.
Sin entrada en `rompimientos/`.

**Notas (brechas declaradas, no inventadas):**
- `usuario.desactivado` (nombre de `mensajeria.md` (g)) se publicó como
  `sujeto.desactivado`, el nombre del productor (`identidad.md` (g)).
- El alcance por `cliente` del `ejecutivo` no viaja en ningún evento: su forma
  está pendiente (DEC-045). Sin él, el pool se calcula solo por rol.
- "Datos de contacto" del cliente no tienen forma definida en ninguna fuente;
  no se agregaron. V1 no notifica al cliente (DEC-023), así que no bloquean.
- oapi-codegen genera `SecuenciaMensaje` y `VersionReclamo` como **alias** de
  `int64`: el contrato no impide convertirlos. Los tipos distintos sin
  conversión los declara el módulo `mensajeria` (prompt 07).

## 2026-10-13 [tracer.6] — cierre de ola (VERSION + specs + paquete TS)

**Resumen:** Se publica **`v0.1.0-tracer.6`**, que cierra la ola de la superficie
de vehículos de `catalogos` (E5-T1, AI27-73). El cambio de forma lo hizo Gonzalo
en el commit anterior; esta entrada corrige el número de ola y cierra la
publicación.

**Contexto (por qué tracer.6 y no tracer.5):** el commit de E5-T1 subía `VERSION`
a `tracer.5`, pero `tracer.5` ya se había consumido en el MFA de identidad
(entrada siguiente). El cambio de vehículos quedó encima de `tracer.5` sin bump
real. Esta ola lo publica como **tracer.6**. Decisión del Lead: tracer.6 se
adelanta para E5-T1; la ola 2 (mensajería, SSE, emergencias) pasa a tracer.7.

**Cambios:**
- `VERSION`: `0.1.0-tracer.5` → `0.1.0-tracer.6`.
- Los seis specs OpenAPI a `0.1.0-tracer.6` (solo `catalogos` cambió de forma; los
  otros cinco suben de número porque el tag versiona el paquete completo).
- `packages/api-client-ts/package.json`: `version` y descripción a tracer.6.

**Compatibilidad:** `make breaking-openapi` confirma los seis specs **compatibles**
con tracer.5. Todo el cambio de E5-T1 es aditivo (rutas nuevas, campos
opcionales): **no** hay entrada en `rompimientos/`. `generate` no modificó ningún
artefacto generado (reproducible). `make verify` y `make test-breaking-gate` en
verde.

## 2026-10-13 [tracer.5] — superficie de vehículos de catalogos (E5-T1)

**Resumen:** Se completa en el contrato de `catalogos` la superficie de
vehículos que E5-T1 (AI27-73) necesita: lectura por lote (C4), respuesta
versionada (C6) y escritura administrativa POST/PATCH (C7), más la lectura
vigente-a-una-fecha (C9). Todos los cambios son **aditivos** (ninguno rompe a los
consumidores de `tracer.4`). Preparado en `AI27-73/E5-T1-registro-de-unidades`;
el Lead publica el tag `v0.1.0-tracer.5`. Esta ola comparte versión con el
cambio de segundo factor de identidad (abajo); al mergear ambas ramas se
reconcilia `VERSION`/`info.version`.

**Cambios (tres commits temáticos):**
- **C6 — respuesta versionada** (`contracts/openapi/catalogos.yaml`): al esquema
  `Vehiculo` se agregan `version` (entero ≥1) y `vigencia_desde`/`vigencia_hasta`.
  **Opcionales** por evolución expand/contract: no rompen a `tracer.4`; el
  servicio los llena siempre. Sube `VERSION` a `0.1.0-tracer.5` y alinea
  `packages/api-client-ts/package.json`.
- **C4 — lectura por lote** (`catalogos.yaml`): `listarVehiculos` acepta el query
  param `ids` (separado por coma, `style: form, explode: false`), mutuamente
  excluyente con `cursor`; respuesta `400` nueva. Evita el patrón N+1 de los
  consumidores.
- **C7 — escritura administrativa** (`catalogos.yaml`): `POST /api/v1/vehiculos`
  (`crearVehiculo`) y `PATCH /api/v1/vehiculos/{id}` (`actualizarVehiculo`), con
  los esquemas `VehiculoEntrada` y `VehiculoCambios`. El PATCH crea una nueva
  versión y emite `catalogo.actualizado` en la misma transacción (P17), sin
  sobrescribir. Incluye `GET /api/v1/vehiculos/{id}` con `?a_fecha`
  (`obtenerVehiculo`, C9), que comparte el path nuevo.

**Regenerado (contrato primero, no editado a mano):**
- `packages/api-client-go/catalogos/catalogos.gen.go`
- `packages/api-client-ts/src/openapi/catalogos.gen.ts`
- Verificado con `make generate` en entorno Linux: la regeneración es
  reproducible (sin deriva en los artefactos de `catalogos`).

**Impacto:**
- `pf-svc-catalogos`: habilita la Fase B de E5-T1 (implementar lecturas con
  `version`, lote, y la escritura POST/PATCH con outbox). Sube su pin a
  `v0.1.0-tracer.5`.
- Consumidores de `tracer.4` (`operacion`, `bff`, `reportes`): sin impacto;
  `tracer.5` es superconjunto compatible.

**Notas:**
- Decisiones abiertas para revisión: `cliente_id` requerido en `VehiculoEntrada`;
  `cliente_id` no editable en `VehiculoCambios`; `409 Conflicto` declarado en
  POST/PATCH sin que el modelo de datos tenga aún una restricción de unicidad.

## 2026-10-16 [tracer.5]

**Resumen:** Se publica **`v0.1.0-tracer.5`** con soporte para segundo factor en la emisión de sesión.

**Cambios:**
- `contracts/openapi/identidad.yaml`:
  - Version bumpeada: `0.1.0-tracer.4` → `0.1.0-tracer.5`
  - `CredencialesEntrada`: agregado campo `segundo_factor` (type: string, nullable)
  - Descripción: el OTP/TOTP es opcional en V1, requerido en V2+. Keycloak lo valida; identidad solo lo transporta.
  - Referencias: DEC-031 (ADR 13), DEC-065 (A-3), DEC-087 (A-15)
  
**Impacto:**
- Backend (`pf-svc-identidad`): puede cambiar firma de `EmitirSesion` para recibir `Credentials` con `SegundoFactor`
- Frontend (`pf-web-frontend-client`): puede agregar campo OTP en formulario de login
- Auditoría interna: se registra en tabla `cambio_identidad` con tipo `sesion.emitida` y flag `segundo_factor_utilizado` en detalle

**Notas:**
- Campo es nullable en V1 para mitigar desincronización entre servicios
- Keycloak ya está configurado con TOTP obligatorio en flujo directo (realm-ai27.json)
- Todos los tipos Go y TypeScript se regeneran automáticamente desde el contrato
- Cierre de ola (Lead): se subió `VERSION` y los seis specs OpenAPI a `0.1.0-tracer.5`
  (los otros cinco sin cambio de forma; suben de número porque el tag versiona el
  paquete completo), más `package.json` del cliente TS. `breaking-openapi` confirma
  los seis compatibles con tracer.4: cambio aditivo, sin entrada en `rompimientos/`.
  Decisión del Lead: tracer.5 se adelanta para el MFA de E4; la ola 2 (mensajería,
  SSE, emergencias) pasa a tracer.6.

## 2026:10:08 13:36

**Resumen:** Se preparó (sin publicar) la **ola contractual 1**, `v0.1.0-tracer.4`,
para `catalogos` y `operacion`. Es la ola que DEC-065 renumeró desde `tracer.3`
tras el retiro de `tracer.2`. Incluye las correcciones respaldadas por fuentes
(aptitud informativa y `APTO_PARA_SALIDA` opcional), la brecha de contrato del
roster de `unidades`, el renombre del átomo a `vehiculo`, el ETA de ADR 20, y un
mecanismo de allowlist de rupturas intencionales por versión. Nada se commitea,
etiqueta ni publica: queda en `feat/tracer-4-ola-1` para que el Lead publique.

**Cambios respaldados por fuentes (DEC-055 / DEC-043 / ADR 31 / ADR 20):**
- `contracts/estados/viaje.estados.yaml`: se retira la guarda `ningun_recurso_no_apto`
  de `ASIGNADO → APTO_PARA_SALIDA`; se agregan `ASIGNADO → EN_EMBARQUE` y
  `ASIGNADO → EN_TRANSITO` (disparador operador) que hacen `APTO_PARA_SALIDA`
  opcional (DEC-043 #1); la guarda de `APROBADO → ASIGNADO` se renombra a
  `escolta_reservada` (ya no menciona aptitud; la aptitud no gatea en V1,
  DEC-055). El enum de 13 estados no cambia.
- `contracts/openapi/operacion.yaml` `asignarRecursos`: el único rechazo 409 queda
  `recurso_no_disponible` (reserva fallida); se elimina `recurso_no_apto`.
  Descripciones reescritas en términos de escolta.
- `contracts/openapi/catalogos.yaml`: la aptitud es informativa en V1; `catalogos`
  devuelve `apto` true/false y NUNCA "desconocida" — ese valor lo calcula el
  consumidor (operacion/bff). Se corrigieron los textos que podían sugerir lo
  contrario.

**Cambios de la ola (D1–D6):**
- **D6b (ruptura):** el átomo de `catalogos` se renombra a `vehiculo`:
  `/api/v1/unidades`→`/api/v1/vehiculos`, `.../aptitud` igual, esquema
  `Unidad`→`Vehiculo`, `listarUnidades`→`listarVehiculos`,
  `aptitudUnidad`→`aptitudVehiculo`.
- **D6a:** roster mínimo de `unidades` en `operacion` (brecha de ADR 33): listar,
  crear, obtener y modificar (activar/desactivar vía `activa`). `Unidad` del roster
  con `id`, `vehiculo_id` (referencia, no FK), `custodios_ids` (1..2), `activa`, y
  `tipo` (patrulla|moto) SOLO LECTURA derivado del vehículo. Queda anotada como
  pregunta abierta de Operación si un custodio puede estar en varias unidades (no
  se restringe en el contrato).
- **D1:** la respuesta de `asignarRecursos` lleva aptitud informativa por átomo
  (`unidades[].aptitud[]` con `recurso`, `recurso_id`, `estado`
  apto|no_apto|desconocido, `motivos`). Sin aptitud agregada por unidad.
- **D2 (ruptura):** `AsignacionEntrada` pasa a `unidades_ids` (1..N);
  `ReasignacionEntrada` manda la escolta completa (`unidades_ids` ≥1 y `motivo`,
  ambos obligatorios) y pierde `custodios_ids`/`unidad_id`.
- **D3 (ruptura):** en `viaje.proto`, `ViajeAsignado`/`ViajeReasignado` marcan
  `unidad_id` y `custodios_ids` como `reserved` (número y nombre) y agregan
  `repeated string unidades_ids`. No se crea v2.
- **D5:** `PATCH /api/v1/viajes/{id}/eta` con 409 `viaje_en_estado_terminal`;
  `Viaje.eta_estimado` fecha-hora nullable (reemplaza el objeto `Eta` con
  `obsoleto`); `operacion` no expone `stale`, lo calcula el `bff` (ADR 20).

**Mecanismo de rupturas intencionales (D4):**
- `rompimientos/v0.1.0-tracer.4.yaml`: allowlist por versión; cada ruptura lista
  la operación/mensaje afectado y su fuente (ADR/DEC).
- `tools/breaking-gate`: tool Go que lee la salida de oasdiff/buf y autoriza SOLO
  las rupturas declaradas en `rompimientos/${VERSION}.yaml`, y SOLO mientras
  `VERSION` sea esa versión; cualquier ruptura no listada sigue fallando.
- `scripts/breaking-openapi.sh` y el nuevo `scripts/breaking-eventos.sh` (al que
  apunta `make breaking` y la invocación de `buf breaking` en CI) pasan su veredicto
  por el gate.
- `scripts/test-breaking-gate.sh` (target `make test-breaking-gate`, paso nuevo en
  CI): prueba el propio mecanismo — una ruptura no listada falla, y la allowlist
  no aplica a otra versión.

**Versión:** `VERSION`, `package.json` y el `info.version` de los seis specs
suben a `0.1.0-tracer.4` (los specs venían rezagados en `tracer.2`).

**Verificación (gate local, salida real):** `make lint`, `check-estados` (13
estados), `check-registro` (12 tipos), `check-tags` (9 paquetes), `breaking` y
`breaking-openapi` (rupturas declaradas aceptadas; el resto compatible),
`test-breaking-gate` y `contract-tests` pasan. El consumidor limpio del gate se
salta sin tag publicado (R5); se verificó de verdad con un consumidor Go por
`replace` al árbol (`.scratch/tracer-4-ola-1/`) que EJECUTA y afirma:
`PuedeTransicionar(ASIGNADO, EN_TRANSITO)` true, la guarda de aptitud ausente, la
forma nueva de asignación/roster/eventos, y el mapeo roles/Audiencia (ocho roles,
`cliente` externo). `check-reproducible` sólo pasará cuando el Lead commitee
fuentes y artefactos juntos; el codegen es determinista (regenerar dos veces da
los mismos bytes).

**Archivos modificados:**
- `VERSION`, `packages/api-client-ts/package.json`
- `contracts/estados/viaje.estados.yaml`
- `contracts/events/ai27/eventos/v1/viaje.proto`
- `contracts/events/INVENTARIO.md` (etiqueta de versión del encabezado)
- `contracts/openapi/catalogos.yaml`, `contracts/openapi/operacion.yaml`
- `contracts/openapi/{_comunes,bff,identidad,reportes}.yaml` (sólo `info.version`)
- `rompimientos/v0.1.0-tracer.4.yaml` (nuevo)
- `tools/breaking-gate/` (nuevo)
- `scripts/breaking-openapi.sh`, `scripts/breaking-eventos.sh` (nuevo),
  `scripts/test-breaking-gate.sh` (nuevo)
- `Makefile`, `.github/workflows/contracts.yml`
- `packages/api-client-go/`, `packages/api-client-ts/src/` (artefactos regenerados)

## 2026:10:06 12:55

**Resumen:** Se reemplazó la plantilla de Pull Request (venía copiada del frontend) por una adaptada al rol de este repo como fuente de contratos.

**Cambios:**
- Se reescribió `.github/pull_request_template.md`: la anterior era la del portal-cliente (comandos pnpm, invariantes de UI), que no aplica. La nueva es específica de `pf-pkg-contracts`: invariantes del freeze (ADR 25), breaking checks de OpenAPI y eventos, codegen reproducible, contract tests que ejecutan, conservación de sustantivos de dominio en español, y manifiesto con tag/SHA/checksums en los releases.

**Archivos modificados:**
- `.github/pull_request_template.md`

## 2026:10:05 22:40

**Resumen:** Se ejecutaron las **pruebas negativas** que exige la definición de
listo del handoff y dos de ellas no estaban documentadas. Las tres pasan. Una
sorprendió: quitar un campo `required` de un cuerpo de petición **no** es un
cambio incompatible, y el gate acierta al no marcarlo.

**Verificación (pruebas negativas, con salida real):**
- `make breaking-openapi` — se agrega `notas` como campo **nuevo y `required`**
  a `CrearViajeEntrada` (`bff.yaml`), que sigue siendo un spec válido para
  `lint-openapi`. Resultado: `1 changes: 1 error, 0 warning, 0 info`,
  `error [new-required-request-property]`, y el script sale **2** (rojo). Al
  revertir: `OK: OpenAPI compatible con v0.1.0-tracer.3`. El invariante «un
  cambio incompatible de OpenAPI rompe CI» está comprobado, no supuesto.
- El caso inverso **no** es incompatible: quitar `destinos` de
  `required: [origen, destinos]` deja el gate en verde, y está bien que sea así.
  `required` en una petición significa «el cliente debe enviar esto»; relajarlo
  amplía lo que el servidor acepta, así que un cliente viejo sigue funcionando.
  Escribir el test al revés habría producido una falsa alarma y, peor, la
  impresión de que el gate estaba probado cuando sólo se había probado que
  dispara ante el caso fácil.
- `make check-reproducible` — se edita a mano `roles.gen.go`
  (`"cliente"` → `"CLIENTE"`). Resultado: `check-arbol-limpio` lo detecta con
  `1 file changed` y sale **2** antes de regenerar, con el mensaje de que los
  `*.gen.*` no se editan a mano. Al revertir: `OK: los artefactos generados
  coinciden con la fuente`.

## 2026:10:05 22:05

**Resumen:** `v0.1.0-tracer.3` sustituye a `v0.1.0-tracer.2`, que se retira.
`tracer.2` se publicó con `roles.EsInterno()` y su gemelo TS `esInterno`
devolviendo la semántica de `Audiencia` invertida (`cliente` dado como interno,
`jefe_operativo` como externo). El defecto de `tracer.2` es el mismo tipo de
problema que el de `tracer.1`: un artefacto publicado que un consumidor resuelve
y en el que no puede confiar.

**Cambios:**
- Versión bumpeada a `v0.1.0-tracer.3` en `VERSION` y `package.json`.
- Se retira `v0.1.0-tracer.2`: se borran su release, sus dos tags y su versión
  en el registry npm, de la misma forma en que se retiró `tracer.1`. No queda
  ningún artefacto defectuoso resoluble.
- Se corrige `tools/gen-roles` (ver la entrada anterior): `esInterno` se genera
  como `r != RolCliente` y la generación falla si el enum deja de contener
  `cliente`.
- `scripts/contract-tests.sh` ejecuta al consumidor limpio (`go run`) en vez de
  sólo compilarlo, con la aserción sobre el mapeo a `Audiencia` para los ocho
  roles. Ese par de cambios es lo que hace imposible que `tracer.3` repita el
  defecto de `tracer.2` sin que CI se ponga rojo.
- `.github/workflows/contracts.yml`: el gate de versión compara también
  `VERSION` con la versión de `packages/api-client-ts/package.json`. Eran dos
  fuentes de verdad escritas a mano; si la segunda se quedaba atrás, el tarball
  publicado llevaría un número distinto al del release.

**Hueco conocido:** `scripts/check-ts-exports.sh` empaqueta el tarball y resuelve
cada subpath de `exports`, pero no ejecuta el TypeScript. No hay, por tanto,
ninguna comprobación de *valor* en TS: que `esInterno` devuelva lo correcto no lo
verifica nadie. El bug invertido venía de un helper único del generador y la
aserción de Go lo cubre, pero el TS se renderiza por separado y eso no lo
garantiza a futuro. Cerrarlo requiere un runner de TS (`node` sobre el tarball
instalado) y merece su propio paso, no un fix de correctness.

## 2026:10:05 21:40

**Resumen:** La prerelease `v0.1.0-tracer.2` se publicó y quedó revealed un
defecto en ella: `roles.EsInterno()` (y su gemelo TS `esInterno`) devolvían la
semántica de `Audiencia` invertida. Se corrige el generador y, sobre todo, se
arregla el fallo del arnés que dejó pasar el defecto: los contract tests
compilaban al consumidor limpio pero no lo ejecutaban, así que todas sus
aserciones eran código muerto.

**Cambios:**
- `tools/gen-roles`: `esInterno` se generaba como `r != <primer rol que NO es
  cliente>`, que con este enum es `jefe_operativo`. Decía "el único externo es
  `cliente`" y hacía justo lo contrario: `EsInterno("cliente")` era `true` y
  `EsInterno("jefe_operativo")` era `false`. Los otros seis roles salían bien por
  casualidad, que es lo que lo hizo pasar desapercibido. Ahora se niega a
  `RolCliente`, y si el enum dejara de contener `cliente` la generación **falla**
  en vez de emitir un mapeo inventado.
- `scripts/contract-tests.sh`: el consumidor limpio pasa de `go build` a `go run`.
  Compilar sólo prueba que los símbolos existen; las aserciones sobre valores
  (mapeo a `Audiencia`, enum de estados, registro de eventos) nunca se
  ejecutaban. Es el mismo fallo de forma que el de `check-ts-exports`: una
  comprobación que no puede fallar no es una comprobación.
- `scripts/contract-tests.sh`: se agrega la aserción que faltaba sobre el mapeo a
  `Audiencia`, para los ocho roles y no sólo para `cliente`.
- `.github/workflows/contracts.yml`: `check-tags` compara el tag prefijado del
  módulo Go con el commit **_solo_ durante la publicación
  (`--verificar-tag-go`), en un paso nuevo justo después de crearlo. Antes se
  comparaba siempre, y en el job `verificar` el tag era el de la release
  anterior, que por definición apunta a otro commit: en cuanto hubo una release
  previa —el estado normal del repo— CI rompía con un mensaje que además
  describía el defecto de `tracer.1`, que no era lo que pasaba.
- `.github/workflows/contracts.yml`: se fija la identidad de git antes de crear
  el tag del módulo Go, se lee el tag existente con `git ls-remote` en vez de
  recrearlo (prereleases son inmutables), y la release se marca `prerelease`
  cuando la versión lleva sufijo. Sin esto la primera publicación salió como
  release estable, que es la señal equivocada donde un humano decide si
  consumirla.
- `scripts/contract-tests.sh`: el módulo es privado, así que el `go get` del
  consumidor necesita credenciales y el runner no tiene ninguna. Se reescriben
  las URLs con una config de git efímera (`insteadOf`) en vez de `.netrc`, que
  go no lee: el fallo era `could not read Username for 'https://github.com'`.

**Verificación:** con la corrección aplicada, `go run` del consumidor limpio
falla contra el tag publicado con `panic: EsInterno("cliente") = true; el
contrato dice false`. Es la evidencia de que el defecto era real y de que la
comprobación nueva lo detecta.

## 2026:10:05 18:56

**Resumen:** Se corrigieron los `exports` del paquete npm, que declaraban
subpaths que no resolvían, y se agregó la comprobación que lo detecta. Se
preparó además la prerelease `v0.1.0-tracer.2`, que sustituye a `tracer.1`
(retirada). El defecto de `tracer.1` fue que su tag resolvía el módulo Go sin
llevar dentro los clientes generados: no había nada importable. Aquí los
artefactos se versionan, y el pipeline verifica que el árbol etiquetado esté
completo y que el manifiesto congele sus bytes antes de publicar.

**Cambios:**
- `packages/api-client-ts/package.json`: los patrones `./openapi/*` y
  `./eventos/*` apuntaban a `./src/openapi/*.ts` y `./src/eventos/*`. Los
  archivos reales se llaman `*.gen.ts`, así que `@ai27-tech/contracts/openapi/bff`
  devolvía `MODULE_NOT_FOUND` en el consumidor. Ahora son `./src/openapi/*.gen.ts`
  y `./src/eventos/*.ts`.
- Se agregó `scripts/check-ts-exports.sh`: empaqueta el tarball que se
  publicaría, lo instala en un proyecto limpio y resuelve cada subpath declarado
  en `exports`. `tsc --noEmit` no lo detectaba, porque nunca resuelve subpaths.
  Probado en positivo y en negativo (con el patrón anterior, que falla).
- Los clientes generados de Go y TypeScript ahora se commitean (decisión de owner,
  opción (a)) y `.gitignore` deja de ignorarlos. Congelar el contrato exige que lo
  que el consumidor resuelve por versión esté en el tag.
- Se agregó el registro de tipos de evento `contracts/events/registro.tipos.yaml`,
  su generador `tools/gen-registro` (Go y TS) y el verificador
  `tools/check-registro`, que contrasta registro, `.proto` e `INVENTARIO.md`.
- Se agregó el enum canónico de roles (ocho roles) y su generador
  `tools/gen-roles`, con validador en runtime: un rol desconocido se rechaza en
  servidor, nunca se degrada a un permiso por defecto.
- `check-reproducible` ahora compara cada artefacto contra su blob en `HEAD` en
  vez de contra el árbol de trabajo. Antes sólo veía lo que la generación dejaba:
  editar a mano un `*.gen.go` y commitearlo pasaba el chequeo, porque regenerar lo
  sobrescribía antes de comparar. Se agrega `check-arbol-limpio` para el caso
  simétrico (editar sin commitear).
- Se agregó `scripts/breaking-openapi.sh` (oasdiff contra el último tag de tracer
  publicado, no contra una rama: una rama no es evidencia de freeze) y `oasdiff`
  quedó anclado en `tools/oasdiff`, como `oapi-codegen` en `tools/openapi-codegen`.
  Antes el script invocaba `npx oasdiff@v1.11.7`, un paquete npm que no existe.
- Se agregó `scripts/check-tags.sh`: el árbol etiquetado debe traer los nueve
  paquetes del módulo Go. Convierte en fallo de CI el defecto de `tracer.1`.
- Se agregó `scripts/contract-tests.sh`: compila un consumidor limpio que importa
  y usa los nueve paquetes contra el tag publicado, más la consistencia del
  registro. Corre en el job `publicar` después de crear el tag prefijado y antes
  de publicar en npm (invariante 7 de ADR 25).
- El manifiesto ahora congela fuentes **y** artefactos (tres clases de checksums,
  incluyendo `package.json` y `tsconfig.json` del paquete npm) y se valida a sí
  mismo como JSON. Se agregó `scripts/verificar-manifiesto.sh`, que comprueba
  coherencia (cada archivo listado hashea igual), completitud (cada archivo del
  alcance está listado, en ambos sentidos) e identidad (tag/SHA contra `HEAD`).
- El job `verificar` ganó breaking de OpenAPI, consistencia del registro y
  contenido del árbol etiquetado; `publicar` verifica el manifiesto y corre los
  contract tests antes de publicar en npm.
- El `README.md` documenta la estructura real, los nuevos objetivos de `make`, el
  orden del pipeline y el estado del freeze.

**Archivos modificados:**
- `.github/workflows/contracts.yml`
- `.gitignore`
- `Makefile`
- `VERSION`
- `README.md`
- `contracts/events/INVENTARIO.md`
- `contracts/events/registro.tipos.yaml` (nuevo)
- `contracts/openapi/_comunes.yaml`
- `contracts/openapi/bff.yaml`
- `contracts/openapi/catalogos.yaml`
- `contracts/openapi/identidad.yaml`
- `contracts/openapi/operacion.yaml`
- `contracts/openapi/reportes.yaml`
- `packages/api-client-go/` (clientes, eventos, estados, roles y registro generados)
- `packages/api-client-go/doc.go`
- `packages/api-client-go/go.mod`
- `packages/api-client-ts/package.json`
- `packages/api-client-ts/package-lock.json`
- `packages/api-client-ts/src/index.ts`
- `packages/api-client-ts/src/` (tipos OpenAPI, eventos, estados, roles y registro)
- `scripts/breaking-openapi.sh` (nuevo)
- `scripts/check-reproducible.sh` (nuevo)
- `scripts/check-tags.sh` (nuevo)
- `scripts/check-ts-exports.sh` (nuevo)
- `scripts/contract-tests.sh` (nuevo)
- `scripts/generar.sh`
- `scripts/manifiesto.sh`
- `scripts/verificar-manifiesto.sh` (nuevo)
- `tools/check-registro/` (nuevo)
- `tools/gen-registro/` (nuevo)
- `tools/gen-roles/` (nuevo)
- `tools/oasdiff/` (nuevo)

## 2026:09:15 14:03

**Resumen:** Se corrigió la publicación del módulo Go, que no se podía resolver
con `go get` porque vive en el subdirectorio `packages/api-client-go/` y el tag
de release `v0.1.0-tracer.1` sólo resuelve el módulo raíz (inexistente).

**Cambios:**
- El job `publicar` ahora crea y empuja, junto al release, el tag prefijado por
  subdirectorio que Go exige para un módulo anidado
  (`packages/api-client-go/vX.Y.Z`), apuntando al mismo commit del release. Es
  idempotente: no recrea el tag si ya existe.
- Se documentó en el `README.md` el esquema de dos tags por release (el limpio
  `vX.Y.Z` para npm/Release/manifiesto y el prefijado para el módulo Go) y se
  aclaró que en `go get` la versión se escribe sin prefijo.

**Archivos modificados:**
- `.github/workflows/contracts.yml`
- `README.md`

## 2026:09:15 13:35

**Resumen:** Se corrigió el paso de publicación de npm del job `publicar`, que
fallaba con `You must specify a tag using --tag when publishing a prerelease
version` al publicar la versión prerelease `0.1.0-tracer.1`.

**Cambios:**
- El paso ahora deriva un dist-tag de npm del sufijo de prerelease de la versión
  (`0.1.0-tracer.1` → `--tag tracer`) y publica con `npm publish --tag`; una
  versión estable (sin sufijo) se publica bajo `latest`. npm no permite publicar
  una prerelease bajo `latest`, de ahí el error.

**Archivos modificados:**
- `.github/workflows/contracts.yml`

## 2026:09:15 12:59

**Resumen:** Se adoptó el formato de `CHANGELOG.md` definido por la regla de
steering `.kiro/steering/changelog.md` y se convirtieron todas las entradas
existentes a ese formato.

**Cambios:**
- Se reescribieron las entradas al formato `## yyyy:mm:dd hora:minuto` con los
  campos `Resumen`, `Cambios` y `Archivos modificados`.
- Se eliminó el envoltorio `## [Sin publicar]` y la referencia al archivo de
  steering anterior (`registro-de-cambios.md`), que fue reemplazado.

**Archivos modificados:**
- `CHANGELOG.md`

## 2026:09:15 12:54

**Resumen:** Se agregó al `README.md` la sección «Cómo funciona» con un diagrama
del flujo del repositorio.

**Cambios:**
- Se documentó el flujo de fuentes contractuales (estados, OpenAPI, eventos) a
  la generación reproducible (gen-estados, redocly bundle +
  oapi-codegen/openapi-typescript, buf generate), la verificación (check-estados,
  lint, breaking, reproducibilidad) y el consumo por versión exacta, con un
  diagrama Mermaid y una explicación paso a paso.
- Se explicó qué se versiona y qué se regenera.

**Archivos modificados:**
- `README.md`

## 2026:09:15 12:53

**Resumen:** Se corrigieron los errores de `redocly lint` que hacían fallar la
canalización de CI en los specs de OpenAPI.

**Cambios:**
- Se cambió `examples` (palabra de OpenAPI 3.1) por `example` en `_comunes.yaml`.
- Se reescribió el patrón inválido en 3.0.x `allOf: [$ref] + nullable: true`: los
  `$ref` a tipos string (`Id`, `Cursor`, `MarcaTiempo`) pasan a `type: string` +
  `nullable: true` con su `format`; los `$ref` a objetos (`AsignacionEntrada`,
  `Eta`) se referencian directamente por ser campos opcionales (ausente = sin
  valor).
- `make lint-openapi` ahora hace `redocly bundle` antes de lintear, de modo que
  el `securityScheme` `bearerCognito` de `_comunes.yaml` queda resuelto y la
  regla `security-defined` no falla al lintear archivos sueltos.
- Se agregó `redocly.yaml` que apaga `info-license` (la licencia vive en
  `package.json`, no por documento).

**Archivos modificados:**
- `contracts/openapi/_comunes.yaml`
- `contracts/openapi/identidad.yaml`
- `contracts/openapi/catalogos.yaml`
- `contracts/openapi/operacion.yaml`
- `contracts/openapi/bff.yaml`
- `contracts/openapi/reportes.yaml`
- `redocly.yaml`
- `Makefile`

## 2026:09:15 12:34

**Resumen:** Se corrigió el paso de breaking check de `buf` en la canalización,
que fallaba en GitHub Actions por intentar clonar el repositorio por HTTPS sin
credenciales.

**Cambios:**
- El paso obtiene la rama base con `git fetch` y compara contra el ref local
  (`buf breaking --against '.git#ref=FETCH_HEAD'`) en lugar del clone HTTPS que
  producía `could not read Username ... exit status 128`.
- Se omite el breaking check de forma explícita cuando `pf-contracts-m` todavía
  no tiene contratos publicados (no hay línea base en el primer release).

**Archivos modificados:**
- `.github/workflows/contracts.yml`

## 2026:09:15 12:33

**Resumen:** Se incorporó una regla de steering de registro de cambios e idioma
de la documentación (posteriormente reemplazada por `.kiro/steering/changelog.md`).

**Cambios:**
- Se agregó la regla obligatoria de `CHANGELOG.md` y de idioma como archivo de
  steering siempre activo, adaptada a este repositorio (Go + TypeScript).
- Se reestructuró `CHANGELOG.md` al formato de entradas fechadas que definía esa
  regla.

**Archivos modificados:**
- `.kiro/steering/registro-de-cambios.md`
- `CHANGELOG.md`

## 2026:09:15 12:06

**Resumen:** Contenido inicial del repositorio, que estaba vacío (hallazgo F-01).
Congela el tracer vertical hacia la versión objetivo `v0.1.0-tracer.1` (ADR 25);
la release la publica CI sobre el tag.

**Cambios:**
- Se agregó la máquina de estados del `viaje` como dato (enum canónico de ADR 19:
  13 estados de progreso, estados V2 inalcanzables, alias histórico
  `EN_BASE_CLIENTE`, condiciones ortogonales `INCIDENCIA`/`SIN_SENAL` y el grafo
  multi-parada).
- Se agregaron los specs OpenAPI del tracer en 3.0.3 (por compatibilidad con
  `oapi-codegen`), congelando la doble superficie de sesión (`bff`
  `/api/v1/sesion` singular pública e `identidad` `/api/v1/sesiones` plural
  interna).
- Se agregaron los eventos Protobuf con su inventario productor → evento →
  consumidores → agregado → clave de orden → sensibilidad.
- Se agregó la generación reproducible de Go y TypeScript y la canalización de CI.

**Archivos modificados:**
- `contracts/estados/viaje.estados.yaml`
- `contracts/openapi/*.yaml`
- `contracts/events/ai27/eventos/v1/*.proto`
- `contracts/events/INVENTARIO.md`
- `tools/gen-estados/`, `tools/check-estados/`, `tools/openapi-codegen/`
- `scripts/generar.sh`, `scripts/manifiesto.sh`
- `buf.yaml`, `buf.gen.yaml`, `codegen/oapi-codegen.base.yaml`, `Makefile`
- `packages/api-client-go/`, `packages/api-client-ts/`
- `.github/workflows/contracts.yml`
- `README.md`, `VERSION`, `.gitignore`
