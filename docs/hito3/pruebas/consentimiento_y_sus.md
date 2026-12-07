# Consentimiento informado, protocolo y cuestionario SUS — RentCar

Este documento reúne todo lo necesario para ejecutar las **5 pruebas con personas reales** externas al curso (`P1` a `P5`) sobre el producto publicado en HTTPS, cumpliendo el criterio **1.3** y los **Anexos A y B** de la rúbrica.

> **Regla de privacidad obligatoria:** nunca anotes ni subas al repositorio el nombre real, correo, teléfono ni la cara de ningún participante. En toda la evidencia solo figuran como `P1`, `P2`, `P3`, `P4` y `P5`.

---

## 1. Texto de consentimiento informado (leer o enviar antes de empezar)

> «Hola, estamos probando una aplicación web de alquiler de vehículos llamada **RentCar** para un proyecto universitario. Te voy a pedir que realices 4 tareas cortas mientras nos dices en voz alta lo que piensas.
>
> - No estamos evaluándote a ti, sino a la aplicación.
> - Puedes detenerte en cualquier momento sin dar explicaciones.
> - No se cobrará dinero real (el pago es simulado con tarjeta de prueba).
> - No guardaremos tu nombre, correo ni rostro en el informe; solo figurarás con un código (`P1`–`P5`) y tu perfil general (por ejemplo, "Estudiante, 21 años").
> - ¿Aceptas participar voluntariamente? *(Si grabas la pantalla: ¿Aceptas también que capturemos/grabemos la pantalla mientras usas la aplicación?)*»

---

## 2. Protocolo rápido durante la prueba (10–12 min por persona)

1. **Antes de iniciar:**
   - Confirma que `docs/hito3/pruebas/guion.md` ya esté subido (`git push`) en GitHub **antes** de la fecha de `P1`.
   - Abre el enlace público HTTPS del cliente con código de origen si quieres que además vea el cupón (o el enlace principal).
   - Ten un cronómetro a mano (el del celular sirve).
2. **Durante las 4 tareas** (lee las tareas exactas de `docs/hito3/pruebas/guion.md`, **sin nombrar botones ni guiar**):
   - Pídele que piense en voz alta (*«¿Qué esperabas que pasara ahí?»*).
   - **No ayudes**, salvo que la persona quede completamente bloqueada. Si la ayudas, marca esa tarea como `Con ayuda · M:SS`.
   - Anota en cada tarea exactamente uno de estos formatos:
     - `Sí · 1:20` (la completó sola y el tiempo que tardó)
     - `Con ayuda · 3:10` (necesitó ayuda y el tiempo)
     - `No` (no pudo completarla)
   - En **«Dónde se trabó»**, anota frases concretas y claras (si fueron dos puntos, sepáralos con `;`).
     - *Tip clave de rúbrica:* luego, en la Tabla de Problemas, deberás copiar **literalmente** ese texto de «Dónde se trabó» y hacer un **commit posterior a la fecha de esa prueba** corrigiendo código fuera de `docs/`, más una captura del antes y otra del después.
3. **Al terminar las 4 tareas:** aplica inmediatamente las 10 preguntas del cuestionario SUS (sección 3).

---

## 3. Cuestionario SUS (Anexo A — 1 = Muy en desacuerdo · 5 = Muy de acuerdo)

Puedes enviarlo por WhatsApp o leerlo en voz alta y anotar el número del **1 al 5** en cada pregunta:

1. Creo que me gustaría usar esta aplicación con frecuencia. `(1 - 5)`
2. Encontré la aplicación innecesariamente complicada. `(1 - 5)`
3. Pensé que la aplicación era fácil de usar. `(1 - 5)`
4. Creo que necesitaría ayuda de una persona con conocimientos técnicos para usarla. `(1 - 5)`
5. Las funciones de la aplicación estaban bien integradas. `(1 - 5)`
6. Pensé que había demasiadas inconsistencias en la aplicación. `(1 - 5)`
7. Imagino que la mayoría de las personas aprendería a usarla muy rápido. `(1 - 5)`
8. Encontré la aplicación muy incómoda de usar. `(1 - 5)`
9. Me sentí con confianza al usar la aplicación. `(1 - 5)`
10. Necesité aprender muchas cosas antes de poder usarla. `(1 - 5)`

### Fórmula de cálculo (0 a 100)
- Preguntas **impares** (`1, 3, 5, 7, 9`): `respuesta - 1`
- Preguntas **pares** (`2, 4, 6, 8, 10`): `5 - respuesta`
- **Puntaje SUS** = `(suma de los 10 resultados) × 2.5`

---

## 4. Plantilla rápida para tomar notas de cada persona

Copia este bloque en tus notas del celular/PC para cada participante (`P1` a `P5`):

```text
Código: P1
Fecha (YYYY-MM-DD):
Perfil (ocupación/edad, sin nombre):
Consentimiento: Sí
¿Es del curso?: No
Tarea 1 (Catálogo y registro): Sí/Con ayuda/No · M:SS
Tarea 2 (Reserva con asistente): Sí/Con ayuda/No · M:SS
Tarea 3 (Pago con cupón BIENVENIDA10 y tarjeta 4242...): Sí/Con ayuda/No · M:SS
Tarea 4 (Aviso de privacidad): Sí/Con ayuda/No · M:SS
Dónde se trabó (texto exacto):
SUS (1 al 10): [ , , , , , , , , , ]
Captura del "antes" tomada: Sí/No
```
