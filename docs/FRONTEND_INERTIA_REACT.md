# Frontend React 19 + TypeScript + Inertia v3 + Tailwind CSS v4

Cobertura completa de vistas operativas conectadas directamente al backend Go (`omnia_medical` bajo RLS `omnia_app`):

| Ruta Web | Página Inertia (`resources/js/pages/`) | Módulos cubiertos |
|---|---|---|
| `/login`, `/two-factor-challenge` | `Auth/Login.tsx`, `Auth/TwoFactorChallenge.tsx` | Autenticación y TOTP RFC 6238 |
| `/dashboard` | `Dashboard.tsx` | Panel clínico, estado RLS y hoja de ruta |
| `/agenda`, `/catalogos` | `Agenda/Index.tsx`, `Catalogs/Index.tsx` | Citas, sucursales y catálogos operativos |
| `/expediente` | `Clinical/Index.tsx` | Expediente clínico inmutable, firmas y enmiendas |
| `/hospital` | `Hospital/Index.tsx` | Mapa de camas (`FOR UPDATE`), admisiones/altas, urgencias triage y órdenes de laboratorio |
| `/farmacia` | `Pharmacy/Index.tsx` | Inventario inmutable, POS y RRHH |
| `/compras` | `Compras/Index.tsx` | Proveedores, órdenes de compra/recepción y almacén general |
| `/finanzas` | `Finance/Index.tsx` | Simulador de honorarios netos, liquidaciones, cotizador SHA-256, nómina y personal sin PII |
| `/facturacion` | `Billing/Index.tsx` | Perfil fiscal CSD y comprobantes CFDI 4.0 |
| `/certificacion` | `Certification/Index.tsx` | 6 pilares NOM-024 en vivo + buscador en 554,495 registros DGIS/SEPOMEX/CIE-10/SAT con caché LRU |
| `/seguridad` | `Security/Index.tsx` | 2FA/TOTP y controles de acceso |
| `/admin` | `Admin/Index.tsx` | Panel Super-Admin (RBAC estricto `superadmin`): KPIs, clínicas, planes, suscripciones, licencias y respaldos |

## Verificación
- `npm.cmd run types:check` (`tsc --noEmit`)
- `npm.cmd run build` (bundle producción Vite Plus)
- `go test -v -count=1 ./tests/feature -run TestFrontendInertiaPagesRenderForClinicAndSuperAdmin`
