# Evidencia de llegada desde red social y embudo — RentCar (Criterio 1.4)

> **Importante antes de publicar:** confirmar que el script de **Cloudflare Web Analytics** (con el token real en `cliente/index.html`) ya esté desplegado en producción **antes o el mismo día** de la publicación en la red social. Las visitas anteriores no se pueden recuperar.

## 1. Datos de la publicación

- **Red social elegida:** *(TikTok / Instagram / Facebook / LinkedIn)*
- **Fecha de publicación:** `YYYY-MM-DD`
- **Enlace a la publicación:** *(pegar URL pública del post/video)*
- **Enlace compartido hacia RentCar:** `https://<tu-cliente-dominio>/?ref=<red>` *(ej. `?ref=tiktok`)*
- **Analítica de terceros:** Cloudflare Web Analytics (sin cookies)

---

## 2. Comparativa de las tres fuentes (entre fecha de publicación y cierre)

> Las fuentes deben cuadrar entre sí: los usuarios registrados/llegados en `eventos_embudo` **no pueden superar** las visitas en Cloudflare Web Analytics ni los clics en el enlace de la red social.

| Etapa | Base de datos (`eventos_embudo`) | Analítica web (Cloudflare) | Red social (estadísticas) |
| --- | --- | --- | --- |
| Alcance / vistas de la publicación | — | — | `0` |
| Llegaron por el enlace (`?ref=...`) | `0` | `0` | `0` *(clics en enlace)* |
| Se registraron | `0` | — | — |
| Completaron pago con cupón (`BIENVENIDA10`) | `0` | — | — |

---

## 3. Consulta SQL ejecutada sobre `eventos_embudo`

Ejecutar en PostgreSQL (base `rentcar`) para obtener el conteo oficial del embudo y tomar captura del resultado:

```sql
SELECT
    origen,
    COUNT(*) AS llegaron_y_registraron,
    COUNT(registro_en) AS se_registraron,
    COUNT(pago_con_cupon_en) AS completaron_pago_con_cupon
FROM eventos_embudo
WHERE llego_en >= 'YYYY-MM-DD 00:00:00-05'
GROUP BY origen
ORDER BY llegaron_y_registraron DESC;
```

Consulta de detalle (sin exponer contraseñas ni datos sensibles, útil para verificación en vivo):

```sql
SELECT id, origen, llego_en, registro_en, pago_con_cupon_en
FROM eventos_embudo
WHERE llego_en >= 'YYYY-MM-DD 00:00:00-05'
ORDER BY llego_en DESC;
```

### Salida pegada de la consulta
```text
(Pegar aquí la salida real de psql antes del cierre)
```

---

## 4. Capturas obligatorias en esta carpeta (`docs/hito3/red_social/`)

Guardar las imágenes en esta misma carpeta con estos nombres:

- `publicacion.png` — Captura de la publicación en la red social donde se vea **la fecha de publicación** y el enlace con `?ref=...`.
- `estadisticas_red.png` — Captura de las estadísticas de la red social (alcance y clics en el enlace).
- `analitica_cloudflare.png` — Captura del panel de Cloudflare Web Analytics mostrando visitas por día y el sitio de origen (*referrer*).
- `consulta_embudo.png` — Captura de la terminal / cliente SQL mostrando el resultado de la consulta a `eventos_embudo`.
