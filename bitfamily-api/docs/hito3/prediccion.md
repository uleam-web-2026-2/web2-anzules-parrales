# Predicción — Hito 3: Criterios 8 y 9

## Alcance
Predicción previa a la implementación de los criterios 8 (pago en efectivo en el local con confirmación por rol del negocio sin comprobante y vencimiento a las 2 horas, sin re-pago si ya está pagado y dejando libre si vence) y 9 (anulación de pago por confirmar al cancelar el registro por cualquier medio, con respuesta `409` ante confirmación posterior).

## Archivos que se planea crear o modificar

* `internal/tareas/modelos.go`: agregar modelo y estados/campos de pago (medio efectivo, estado por confirmar/pagado/vencido/anulado, marca de creación/vencimiento y estado/vinculación de pago en `Tarea`).
* `internal/tareas/servicio.go`: agregar lógica de pago en efectivo y confirmación sin comprobante por rol de negocio, evaluación de vencimiento de 2 horas con reloj inyectable (sin dormir 2 horas reales), bloqueo si ya está pagado, liberación si vence, anulación de pagos por confirmar al cancelar la tarea y error de conflicto al confirmar un pago anulado.
* `internal/tareas/repositorio.go`: ampliar la interfaz del repositorio si se necesita persistir/consultar el pago y su estado.
* `internal/almacen/tareas.go` y `internal/almacen/tareas_sqlc.go` (y `db/schema.sql` / `db/consultas.sql` si aplica): persistir y recuperar los campos del pago tanto en GORM como en `TareasSqlc`.
* `internal/transporte/tareas.go` y `internal/transporte/dtos.go`: exponer los endpoints/peticiones para iniciar y confirmar pago en efectivo, incluir el estado/medio de pago en las respuestas y devolver `409 Conflict` cuando se intente confirmar un pago anulado.
* `internal/tareas/criterios_8_9_test.go`: agregar `TestCriterio8...` y `TestCriterio9...` validando vencimiento de 2 horas sin esperas reales, bloqueo de re-pago, liberación al vencer, anulación al cancelar y `409` en confirmación tardía, sin modificar pruebas existentes.
* `openapi.yml`: documentar los endpoints/campos de pago en efectivo y la respuesta `409`.