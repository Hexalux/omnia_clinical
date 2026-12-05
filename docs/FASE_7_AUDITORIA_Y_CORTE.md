# Fase 7 — Auditoría Integral de Seguridad, Documentación y Plan de Corte

## Checklist de Seguridad y Cumplimiento Verificado

| Control | Implementación | Verificación |
|---|---|---|
| **Aislamiento PostgreSQL RLS** | `tenancy.RunInTenant` (`SET LOCAL` por transacción) + `tenancy.RequireTenant` | `TestPostgresRLSIsolationAndPoolSafety` (100 tx concurrentes con rol `omnia_app NOBYPASSRLS`) |
| **Aislamiento Cross-Tenant / Anti-IDOR** | Consultas acotadas por `tenant_id` + respuestas `404` ante intentos cruzados | `TestPhase7CrossTenantIsolationAuditAcrossAllModules` |
| **Autenticación + TOTP (2FA)** | Rate-limit `5/min`, RFC 6238, secreto cifrado con `crypt.EncryptString` | `TestFullTOTPEnrollmentAndLoginChallengeFlow` |
| **Licencias y Permisos en Backend** | `security.RequireLicense` + `security.RequirePermission` (incluye expiración) | `TestLicenseAndPermissionEnforcementOnSecurityRoute` |
| **Protección PII / PHI en reposo** | `CURP`, `RFC`, `NSS`, llave CSD cifrados en BD y marcados `json:"-"` | `TestPhase4...`, `TestPhase5...`, `TestPhase6...` |
| **Inmutabilidad Clínica (NOM-004)** | Firma SHA-256 + `409 Conflict` ante mutación + enmiendas versionadas | `TestPhase4ClinicalImmutabilityEncryptionLabAndHospital` |
| **Libro Inmutable de Farmacia** | Encadenamiento SHA-256 + bloqueo de stock negativo | `TestPhase5PharmacyImmutableLedgerPosAndRrhhEncryption` |
| **Compatibilidad API `/api/v1/*`** | Tokens SHA-256, Checador idempotente, Webhooks HMAC, PrintAgents | `TestPhase2ApiTokensAttendanceWebhooksAndPrintAgents` |
| **Facturación CFDI 4.0** | XML 4.0, Cadena Original, firmado RSA-SHA256 CSD, adaptador PAC | `TestPhase6Cfdi40XmlSigningAndStamping` |

## Estrategia de Corte Gradual (*Strangler Fig* con Nginx)

Mientras se realiza el corte definitivo desde `Omnia_Medical` (PHP en `:8000`) hacia `Omnia_Clinical` (binario Go en `:8080`):

```nginx
upstream omnia_go  { server 127.0.0.1:8080; }
upstream omnia_php { server 127.0.0.1:8000; }

server {
    listen 443 ssl http2;
    server_name app.omniaclinical.mx;

    # Fase 2: APIs de borde y webhooks ya servidos en Go
    location ^~ /api/v1/asistencia/ { proxy_pass http://omnia_go; }
    location ^~ /api/clinic-webhooks/ { proxy_pass http://omnia_go; }
    location ^~ /api/print-agents/ { proxy_pass http://omnia_go; }

    # Fases 1, 3, 4, 5, 6: Módulos web Inertia en Go
    location ~ ^/(login|logout|two-factor-challenge|dashboard|seguridad|agenda|catalogos|expediente|farmacia|facturacion) {
        proxy_pass http://omnia_go;
    }

    # Fallback temporal hacia legado PHP hasta apagado final
    location / { proxy_pass http://omnia_php; }
}
```

## Operación y Despliegue
```powershell
# Desarrollo local
laravel migrate --seed
npm.cmd run dev

# Build de producción (un solo binario Go + assets Vite Plus)
npm.cmd run build
go build -o omnia-clinical.exe .

# Suite completa de verificación
npm.cmd run types:check
go vet ./...
go test -v -count=1 ./...
```
