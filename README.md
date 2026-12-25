# strix-core-kit

Lo que comparten los cores del ERP de Hivestrix: los clientes de divisiones, terceros y marca, el
evaluador de reglas de RRHH, el tipo de cambio y los límites de los números. Vive aquí para que
exista **una** copia y no una por repo.

Lo que sirve a cualquier producto (login, permisos, bases por tenant, eventos, archivos) vive desde
v0.27.0 en [strix-kit](https://github.com/HiveStrix/strix-kit), un repo privado. Este módulo se apoya
en él.

## Por qué existe

Cuatro Cores —`strix-expenses`, `strix-costing`, `strix-clients` y `core-tasks`
(dado de baja el 2026-08-25)— llevaban cada uno su copia de `auth` y `pdp`, en dos generaciones. El riesgo no
era la repetición sino la divergencia silenciosa: ambas copias compilan, ambas
pasan sus pruebas, y la que se queda atrás sigue aceptando lo que la otra ya
rechaza sin que nada lo señale.

Cuando se midió, ya había pasado. La copia sin timeout dejaba que un PDP colgado
retuviera la petición en lugar de denegarla, y —lo más caro— el propio `.proto`
del contrato estaba duplicado: cada Core había editado el comentario del campo
`action` para describir lo que ya hacía, hasta que uno nombró sus acciones de
forma que un `forbid` de la política dejó de coincidir por nombre y cualquier
`member` podía borrar clientes.

El detalle completo está en
[gitops#38](https://github.com/HiveStrix/Hivestrix-gitops/issues/38).

## Qué hay

| Paquete | Qué es |
|---|---|
| `divisions` | Cliente de plataforma para el árbol organizacional (`ValidateRefs` batch, `Subtree`, `Path`) y, desde v0.10.0, para los catálogos de plataforma por el mismo `Dial`: `CostCenters()` y `AssetTypes()` (interfaz `Catalogs`), cada uno con su caché por tenant y stub fail-closed. Desde v0.14.0, `Client` expone `Ancestors` (ids raíz..nodo) y `CostCentersClient` `Anchor` (el `division_id` del centro de costo) y el paquete agrega `CheckCoherence(ctx, cats, divisionID, costCenterID)` — función libre, no método de la interfaz — para validar división↔centro de costo (coherente sii el ancla de C es D o un ancestro de D). Cómo lo adopta un core: `Hivestrix-gitops/docs/catalogs-adoption-guide.md` |
| `parties` | Cliente de plataforma para terceros (`core-clients`): `LookupSuppliers` batch, con el token del caller y SIN caché — `active` e `issues_receipt` deben ser frescos al escribir una compra. `Dial(addr, WithServiceTokens(ts))` para las llamadas sin usuario; ídem en `divisions` |
| `brand` | Cliente de plataforma para la identidad de marca de la empresa (`core-brand`): `Get` (perfil, colores con su tinta y contraste WCAG, referencias de logos, tipografía) y `Logo(variante)` (el byte, cacheado por sha256). Postura opuesta a `divisions`: **la marca adorna, nunca bloquea**. Caché en memoria por tenant (TTL 1 min) con *stale-while-error*: si `core-brand` no contesta devuelve la última conocida, y si nunca tuvo nada `&Brand{Configured: false}`; el único error es `ErrNoTenant`. Una negativa de autenticación (audiencia faltante en `CORE_BRAND_AUDIENCE`) tampoco se propaga, pero se registra como error. `Open(addr)` devuelve `Stub{}` (fail-open) con dirección vacía; `Dial(addr, WithServiceTokens(ts))` para llamadas sin usuario; `Invalidate(tenant)` para quien consuma `brand.identity.updated.v1` |
| `hcmrules` | Desde v0.17.0, el evaluador del motor de reglas HCM (ADR `Hivestrix-gitops/docs/decisions/hcm-cores.md` §2), funciones puras sin I/O: `EvalFormula`/`CheckEligibility` resuelven un `kind` registrado (nunca un DSL), `EvalBracket`, `ResolveCalendar` y `DecodeValues`, que convierte los coeficientes JSON de `GetRuleset` a decimales exactos sin pasar por float. Los datos viven en `core-hcmrules`; el consumidor pide la foto una vez y evalúa local. Vino de `strix-hcm-rules/pkg/rules` al llegar su segundo consumidor (`core-leave`), y agrega los kinds `vacation_proportional` y `vacation_period_vesting`. Desde v0.18.0, para `core-payroll`: `cesantia_cr_art29` (CT art. 29 como lo aplica el MTSS: la tasa de la fila de los años **completos** × los años contados —la fracción suma un año pero no sube de fila— con tope, y días fijos bajo el año; los bordes de 6 y 12 meses son coeficientes, no código), `fixed_term_indemnity_cr` (art. 31: un día por cada 7 trabajados o fracción, con mínimos de 3 y 22), `absence_employer_share` (la parte patronal de un día de ausencia subsidiada por bandas, p. ej. enfermedad CCSS 50 % días 1-3), el coeficiente opcional `band<i>_exclusive` en `preaviso_cr` (art. 28 dice «exceda de» seis meses y «después de» un año; sin el flag sigue `>=`, así que las filas sembradas no cambian; `band_count` negativo o fraccionario pasa a ser error) y `EvalBracketIncremental(tiers, antes, después)` para el ISR acumulado del mes. Todo conteo de bandas o filas (`band_count`, `row_count`, `sub_year_band_count`) tiene que ser un entero en [mínimo, 100], comprobado sobre el decimal antes de convertirlo: `core-hcmrules` evalúa en su preview los coeficientes que manda el llamante, y un conteo enorme no puede dimensionar una reserva de memoria. `cesantia_cr` queda registrado solo para que sus filas sigan evaluando hasta cerrarse: su forma acumulativa no es la del art. 29 |
| `fx/bccr` | Desde v0.18.0, el cliente del API REST SDDE del BCCR para el tipo de cambio de referencia (317 compra, 318 venta), el primero de la plataforma. Token Bearer por config (secreto de plataforma), timeout por intento, reintentos con backoff que respeta `Retry-After` **solo** en 429/5xx, valores `decimal` leídos del literal JSON (nunca float), y cada `Rate` lleva el cuerpo crudo y su SHA-256 como evidencia. Una fecha sin valor es `ErrNotPublished`, nunca el día anterior (el BCCR publica todos los días); 401/403 casan con `ErrTokenRejected` para avisar que hay que regenerar el token, y 404 con `ErrEndpointNotFound`, porque el estándar también da un token vencido como causa de un 404 (el job alerta por ambos). Nunca sigue un redirect: el token solo va a la URL base configurada. Sin caché: guardar lo leído (el `fx_rates` inmutable de payroll) y no volver a pedirlo en un recálculo es del core |
| `textnorm` | Normalización de nombres para búsqueda sin `unaccent` |
| `decimals` | Límites de magnitud y precisión para los números que manda un usuario, antes de que lleguen al cálculo o a la base |
| `measure` | Unidades de medida, conversiones y redondeos de cantidades |
| `gen/divisions/v1` | Stubs del contrato de `core-divisions` (árbol, centros de costo, tipos de activo), generados de una copia sincronizada del proto |
| `gen/brand/v1` | Stubs del contrato de `core-brand` (marca y galería de fotos), ídem |
| `gen/clients/v1` | Stubs del contrato de `core-clients`, ídem |

## Puentes

Estos paquetes ya no tienen código acá: cada uno es un archivo que reexporta el de `strix-kit`, para
que un core suba de versión sin tocar sus imports.

`auth`, `auth/clientauth`, `authz`, `pdp`, `capabilities`, `tenancy`, `tenantctx`, `idempotency`,
`ratelimit`, `outbox`, `natsconn`, `telemetry`, `blob`, `uiserve` y `gen/authorization/v1`.

- Un tipo de acá y el de `strix-kit` son **el mismo** tipo: se pueden mezclar imports de los dos.
- Un puente no crece. Lo nuevo se usa importando `strix-kit`.
- Se borra cuando ningún repo lo importe desde acá.
- `cmd/capcheck` no tiene puente. Los CI que lo corren con un tag (`capcheck@v0.23.0`,
  `capcheck@v0.25.0`) siguen igual: esos tags no se borran.

Cómo se usa cada uno (nombres de acciones, `MachineAllow`, `private_key_jwt`, catálogo de
operaciones) está en el
[README de v0.26.0](https://github.com/HiveStrix/strix-core-kit/blob/v0.26.0/README.md), la última
versión con ese código adentro.

## Subir un core a v0.27.0

`strix-kit` es privado y los builds de los cores no tienen credenciales para leerlo. Por eso cada
core guarda la versión que usa en `gomodules/`. Es un cambio de una sola vez, en el mismo PR:

1. `export GOPRIVATE='github.com/HiveStrix/*'` y
   `go get github.com/hs-javierviquez/strix-core-kit@v0.27.0`. Necesita acceso de lectura a
   `strix-kit`.
2. Copiar de `$(go env GOMODCACHE)/cache/download/github.com/!hive!strix/strix-kit/@v/` los archivos
   `.info`, `.mod` y `.zip` de esa versión a `gomodules/github.com/!hive!strix/strix-kit/@v/`.
3. En el Dockerfile, copiar `gomodules/` antes de `go mod download` y poner
   `GOPROXY=file:///<ruta>/gomodules,https://proxy.golang.org`. La misma variable en el CI.
   **Sin** `GOPRIVATE` en ninguno de los dos: con ella Go se salta la carpeta y busca el repo.

**No mezclar `strix-kit` con una versión de este módulo anterior a v0.27.0.** Go no lo impide y falla
de dos formas: el tenant que guarda un paquete llega vacío al otro, sin error, o el programa no
arranca porque `authorization/v1/authorization.proto` queda registrado dos veces.

Un arreglo urgente para un core que todavía no subió sale como `v0.26.x`, desde una rama hecha sobre
`v0.26.0`.

## Números que manda un usuario

Todo número que venga de un usuario pasa por `decimals` **en la frontera**, antes
del cálculo y antes de la base:

```go
monto, err := decimals.Parse(req.GetAmount(), "monto")   // límites Money
factor, err := decimals.ParseWith(s, "factor", decimals.Factor)
```

No es una validación de formulario que el front pueda cubrir. Un `decimal` cuesta
casi nada en memoria y **un byte por dígito al renderizarlo**, y un Core renderiza
todo lo que persiste: un `1e9` que entre sin filtro se convierte en ~1 GB de
asignación al escribirlo de vuelta. Así murió `core-expenses` dos veces
(`OOMKilled`, sin dejar log, porque `SIGKILL` no deja escribir). El chequeo es
barato precisamente porque nunca renderiza.

Ojo con los números que van a la base **como string** sin parsearse en Go: ahí no
hay nada que los rechace, y `numeric` de Postgres acepta magnitudes que después
nadie puede leer de vuelta.

## Cómo lo adoptaron los cores (v0.23.0, 2026-10-11)

Los 13 cores en producción (billing, clients, costing, divisions, expenses,
hcm-rules, inbox, inventory, leave, maintenance, payroll, people y time) están
en **v0.23.0**. Un core nuevo copia este cableado:

- **Catálogo y gate.** Un paquete `capabilities` propio embebe
  `capabilities/catalog.yaml` (`//go:embed` + `capabilities.MustParse`) y el gate
  se construye con `authz.Effects(cat.Effects())`. El CI corre
  `capcheck@v0.23.0` con los `--package` del core (incluido `shell.v1`, el
  `WidgetService`). Toda entrada `read` es de verdad de solo lectura: el
  asistente la llama libremente. La prueba que lo sostiene (strix-leave y
  strix-time, `internal/handlers/reads_integration_test.go`) abre un pool con
  `options=-cdefault_transaction_read_only=on`, corre cada entrada `read` por su
  handler real y cruza la tabla con el catálogo para que una entrada nueva sin
  prueba haga fallar el test.
- **Idempotencia**, cuatro piezas:
  1. el interceptor, `idempotency.New(base, cat.MethodEffects()).Unary()`,
     después del de `auth`;
  2. la migración: `idempotency.Migration` copiada como migración goose del
     core, con un test que falla si la copia diverge de la del kit. **Antes,
     `grep -rn idempotency_keys migrations/`**: el SQL del kit no califica la
     tabla, así que si el core ya tiene una `idempotency_keys` propia la
     migración no crea nada en silencio y toda escritura con clave termina en
     `Unavailable`. strix-inventory renombró la suya (llaves de dominio) a
     `operation_idempotency_keys` (`migrations/00028_idempotency_del_kit.sql`);
     strix-maintenance conserva su interceptor propio del modo campo
     (`internal/grpcmw/idempotency.go`, `migrations/00034_idempotency_keys.sql`)
     y no usa el del kit;
  3. el barrido: `Cleanup(ctx, tenant)` cada hora sobre `Pools().KnownTenants()`,
     resolviendo con `PoolForBackground` (strix-billing
     `cmd/api/idempotency_sweep.go`);
  4. la cabecera: grpc-gateway no reenvía `Idempotency-Key` (no es cabecera
     permanente de IANA). El `runtime.WithMetadata` del gateway del core la
     copia a `idempotency.MetadataKey` (strix-billing `internal/server/server.go`).
     El BFF del Shell solo la deja pasar.

  Un llamador M2M que escribe manda la clave en la metadata: una
  `idempotency_key` de dominio en el cuerpo no la reemplaza.
- **NATS.** `outbox.Dial`/`Connect` pasan por `natsconn`; el spec declara
  `NATS_SERVICE_NAME` en `config` y `NATS_USER` y `NATS_PASSWORD` en `secrets`
  (los dos, para que lleguen juntos al pod). Desde el 2026-10-11 cada core
  conecta con su usuario, cuyos permisos salen de su `events/catalog.yaml`
  (Hivestrix-gitops, `docs/ai-ready-infra-runbook.md` §5).
- **Pools y relay.** Los defaults de v0.22.0/v0.23.0 sin configuración extra:
  techo de 3 conexiones por tenant, cierre de pools ociosos y relay adaptativo.
- **Todavía sin adoptar** (existen desde v0.21.0): `telemetry`, `ratelimit` y
  `blob`. Ningún core en producción los cablea al 2026-10-11.

## Los protos

Los `.proto` bajo `proto/` son **copias sincronizadas**; el original de cada
uno vive en el repo que implementa el servicio (`strix-auth` para
`authorization.v1`, `strix-divisions` para los tres archivos de `divisions.v1`,
`strix-clients` para `clients.v1`, `strix-brand` para `brand.v1` — la lista es `SYNCED` en el Makefile). El contrato empieza en `syntax = `: la prosa
anterior es la cabecera de cada repo y no participa del diff. `make
check-proto` falla si alguna copia divergió en algo que no sea el
`go_package`, y `make sync-proto` las repone.

De `authorization.v1` queda acá **solo el texto**; el código generado vive en `strix-kit`. No se mueve
porque strix-auth y strix-kit son privados y no se pueden leer entre sí: el CI de cada uno compara su
copia contra este texto público.

El guardián de verdad vive en el CI del repo DUEÑO de cada contrato (los
repos privados pueden leer esta copia pública; al revés no): strix-auth,
strix-divisions y strix-clients fallan su CI si esta copia queda atrás. La de authorization
divergió dos semanas sin ese guardián (2026-08); no volvió a pasar.

## Desarrollo

```
export GOPRIVATE='github.com/HiveStrix/*'   # strix-kit es privado
make test          # go test ./...
make generate      # buf generate
make check-proto   # compara las copias con sus originales (necesita gh)
```

El CI baja `strix-kit` con una llave que solo lee ese repo (secreto `STRIX_KIT_DEPLOY_KEY`). No usa
caché de Go y este repo no lleva `gomodules/` ni `vendor/`: es público y publicaría ese código.
