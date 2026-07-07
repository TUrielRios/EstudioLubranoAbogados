# Estudio Lubrano — Sistema Integral

Sistema web interno para el estudio jurídico. Monolito modular: backend en Go
(Gin + PostgreSQL + Redis), frontend en Next.js 15.

## Estructura

```
api/    Backend Go (internal/{auth,users,contacts,calls,telephony,ai,calendar,dashboard,excel,settings})
web/    Frontend Next.js 15
```

## Requisitos

- Docker + Docker Compose
- Go 1.24+ (solo si querés correr el backend sin Docker)
- Node 22+ y pnpm (solo si querés correr el frontend sin Docker)

## Levantar el entorno local

```bash
cp .env.example .env        # ajustar JWT_SECRET antes de producción
make up                     # levanta postgres, redis, api, web
make migrate-up             # aplica las migraciones
make seed-admin              # crea un usuario admin de prueba
```

Usuario admin por defecto (configurable con `SEED_ADMIN_EMAIL` / `SEED_ADMIN_PASSWORD`):
`admin@estudiolubrano.local` / `cambiar123`

- API: http://localhost:8080/api/v1 (health check en `/health`)
- Web: http://localhost:3000

## Comandos útiles

| Comando | Qué hace |
|---|---|
| `make up` / `make down` | Levanta / apaga todos los servicios |
| `make logs` | Logs de api + web |
| `make migrate-up` / `make migrate-down` | Migraciones de base de datos |
| `make sqlc-generate` | Regenera el código Go a partir de `api/db/queries/*.sql` |
| `make seed-admin` | Crea el usuario admin inicial |

## Estado del proyecto

**Fase 1** — autenticación (JWT + recuperación de contraseña), gestión de
usuarios, contactos (CRUD + búsqueda), importación de Excel, dashboard,
cola de llamadas (sin telefonía real todavía — `internal/telephony` usa un
proveedor mock detrás de una interfaz lista para conectar un proveedor VoIP
real sin tocar el resto del sistema).

**Fase 2** — IA conversacional para WhatsApp/Instagram (`internal/ai`, OpenAI
GPT-5 Nano) con agendamiento vía Google Calendar (`internal/calendar`).
Ambos módulos están completos en código pero **no funcionan hasta cargar
credenciales reales** — sin ellas responden con un error claro en vez de
romper el resto de la app. Ver la sección siguiente para configurarlas.

Pendiente para fases siguientes: integración VoIP real (`internal/telephony`
sigue en mock), panel de auditoría completo, grabación de llamadas.

### Configurar IA (WhatsApp/Instagram + Google Calendar)

Todas las credenciales van en `.env` — nunca hardcodeadas en el código. Si
alguna falta, ese módulo específico queda deshabilitado con un mensaje claro
("no configurado") en vez de romper el arranque de la API.

**OpenAI (GPT-5 Nano)**
1. Crear una API key en platform.openai.com.
2. `OPENAI_API_KEY=sk-...` en `.env`. `OPENAI_MODEL` ya viene con el default correcto (`gpt-5-nano`).

**Meta (WhatsApp Cloud API + Instagram Messaging)**
1. Crear una app tipo "Business" en developers.facebook.com con los productos WhatsApp e Instagram.
2. `META_APP_SECRET` y `META_ACCESS_TOKEN` salen del panel de la app.
3. `META_PHONE_NUMBER_ID` es el ID del número de WhatsApp configurado en la app.
4. `META_VERIFY_TOKEN` lo elegís vos (cualquier string) — es el mismo valor que vas a poner al configurar el webhook en el panel de Meta.
5. Configurar el webhook apuntando a `https://tu-dominio/api/v1/webhooks/meta` con el verify token de arriba. En local hace falta un túnel (ngrok o similar) porque Meta necesita HTTPS público.

**Google Calendar**
1. Crear un OAuth Client (tipo "Desktop" o "Web") en console.cloud.google.com con la Calendar API habilitada.
2. `GOOGLE_CLIENT_ID` y `GOOGLE_CLIENT_SECRET` salen de ahí.
3. `GOOGLE_REFRESH_TOKEN` se obtiene una única vez completando el flujo de consentimiento OAuth con la cuenta de Google que tiene el calendario del estudio (scope `https://www.googleapis.com/auth/calendar`). Cualquier script estándar de OAuth2 de Google sirve para esto — no hay un endpoint propio en esta app para generarlo.
4. `GOOGLE_CALENDAR_ID` y `GOOGLE_TIMEZONE` ya tienen defaults razonables (`primary` y `America/Argentina/Buenos_Aires`).

### Endpoints nuevos (Fase 2)

| Método | Ruta | Rol | Qué hace |
|---|---|---|---|
| `GET/POST` | `/api/v1/webhooks/meta` | público (verificado por firma) | Webhook de WhatsApp/Instagram |
| `GET` | `/api/v1/ai/conversations` | admin, supervisor | Listar conversaciones de la IA |
| `GET` | `/api/v1/ai/conversations/:id` | admin, supervisor | Ver una conversación completa |
| `GET` | `/api/v1/calendar/meetings` | admin, supervisor | Próximas reuniones agendadas |
| `POST` | `/api/v1/calendar/meetings` | admin, supervisor | Crear una reunión manualmente |
| `DELETE` | `/api/v1/calendar/meetings/:googleEventId` | admin, supervisor | Cancelar una reunión |
