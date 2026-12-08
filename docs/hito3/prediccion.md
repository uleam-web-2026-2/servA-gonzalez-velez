# Predicción de archivos — Criterios 8 y 9 (Hito 3 · Cambio del cliente)

Lista de archivos que se modificarán o crearán para implementar el **Criterio 8** (pago en efectivo en el local con vencimiento de 2 horas y confirmación sin comprobante) y el **Criterio 9** (anulación del pago por confirmar al cancelar la reserva, respondiendo `409` ante una confirmación posterior):

1. **`internal/reservas/pago.go`**
   - Agregar constantes de medios de pago (`tarjeta`, `efectivo`), estados adicionales de solicitud (`por_confirmar`, `vencido`, `anulado`) y errores de dominio (`ErrYaPagada`, `ErrPagoVencido`, `ErrPagoAnulado`, `ErrReservaCancelada`, `ErrNoConfirmable`).
   - Extender el modelo `SolicitudPago` con los campos `Medio`, `Referencia`, `Comprobante` y `VenceEn`.
   - Definir la interfaz opcional `RepositorioPagosDirectos` (sin alterar `RepositorioPagos` para mantener intactas las pruebas existentes).

2. **`internal/reservas/servicio.go`**
   - Incorporar reloj inyectable en `Servicio` (`ConReloj`) para comprobar el vencimiento de 2 horas en pruebas sin esperar tiempo real.
   - En `CambiarEstado`, anular automáticamente cualquier pago en estado `por_confirmar` cuando la reserva pase a `cancelada`.

3. **`internal/reservas/quien.go`**
   - En `CancelarPor`, anular automáticamente cualquier pago en estado `por_confirmar` al cancelar la reserva.

4. **`internal/reservas/pagar.go`**
   - Validar explícitamente que una reserva ya `pagada` no pueda volver a pagarse por ningún medio.
   - Permitir reintentar el pago cuando una solicitud previa esté vencida, anulada o rechazada.
   - Implementar la creación de pagos en efectivo (estado `por_confirmar`, vencimiento a 2 horas), la confirmación por el rol del negocio sin comprobante, el control de vencimiento y el rechazo por conflicto cuando el pago fue anulado o la reserva cancelada.

5. **`internal/almacen/pagos.go`**
   - Implementar los métodos de `RepositorioPagosDirectos` sobre PostgreSQL/GORM: registrar solicitud directa (sin pasar por `cola.mensajes`), confirmar solicitud, marcar vencida y anular pagos `por_confirmar` de una reserva.

6. **`internal/transporte/pagos.go`**
   - Extender `POST /reservas/{id}/pago` para aceptar `medio: "efectivo"` (manteniendo `"tarjeta"` por defecto).
   - Registrar el endpoint `POST /reservas/{id}/pago/confirmar` restringido al rol del negocio (`agente` → `200`, otro rol → `403`, pago anulado/reserva cancelada/vencido → `409`).
   - Mapear los nuevos errores de dominio en `responderErrorPago`.

7. **`internal/reservas/criterios_8_9_test.go`** *(nuevo)*
   - Pruebas unitarias `TestCriterio8_...` (pago en efectivo, confirmación sin comprobante, vencimiento tras 2 horas usando reloj simulado, bloqueo de doble pago y liberación tras vencimiento) y `TestCriterio9_...` (anulación del pago al cancelar la reserva).

8. **`internal/transporte/criterios_8_9_test.go`** *(nuevo)*
   - Pruebas HTTP `TestCriterio8_...` y `TestCriterio9_...` verificando códigos de estado de la API (`201`/`202`, `200`, `403`, `409`) y que la reserva permanezca cancelada tras intentar confirmar un pago anulado.

9. **`docs/openapi.yaml`** *(documentación de contrato, no cuenta en la métrica de código)*
   - Actualizar `POST /reservas/{id}/pago` con el campo `medio` y documentar `POST /reservas/{id}/pago/confirmar` y sus respuestas (`200`, `403`, `409`).
