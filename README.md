# Wind Orders API

API GraphQL de gestión de usuarios, productos y órdenes construida con Go, gqlgen y PostgreSQL. Incluye autenticación JWT stateless, autorización por propietario, operaciones de stock atómicas, DataLoader por petición, migraciones goose y un entorno Docker reproducible.

## Arquitectura

El proyecto sigue Clean Architecture con dependencias dirigidas hacia el dominio:

- `internal/domain`: entidades, invariantes, errores tipados y puertos.
- `internal/usecase`: casos de uso de autenticación, productos y órdenes; no importa pgx, HTTP, JWT ni gqlgen.
- `internal/adapters`: repositorios PostgreSQL, JWT y bcrypt.
- `internal/delivery/graphql`: schema generado, resolvers, middleware, mapeo de errores y DataLoaders.

```text
cmd/
  api/                  servidor HTTP/GraphQL
  migrate/              ejecutor de migraciones embebidas
  seed/                 ejecutor del seed idempotente
graph/                   schema GraphQL
internal/
  domain/                entidades, reglas, puertos y errores
  usecase/               lógica de aplicación
  adapters/
    repository/postgres/ persistencia pgx
    security/             JWT y bcrypt
  delivery/graphql/      transporte GraphQL
migrations/              migraciones goose versionadas
seed/                    productos iniciales
```

El dinero se conserva como centavos enteros (`BIGINT`/`domain.Money`) hasta el borde GraphQL. Los UUID se generan en la aplicación, todas las fechas se guardan como `TIMESTAMPTZ` y se normalizan a UTC.

## Requisitos

- Docker 24+ y Docker Compose v2, o
- Go 1.25+ y PostgreSQL 17+ para ejecución local.

## Variables de entorno

| Variable | Requerida | Valor habitual | Descripción |
|---|---:|---|---|
| `DATABASE_URL` | Sí (local) | — | DSN PostgreSQL para la API y comandos de datos. Compose la construye. |
| `JWT_SECRET` | Sí | — | Secreto HMAC de al menos 32 caracteres. |
| `JWT_ISSUER` | No | `wind-orders-api` | Issuer esperado en los tokens. |
| `JWT_EXPIRATION` | No | `1h` | Duración Go válida y positiva. |
| `BCRYPT_COST` | No | `12` | Coste bcrypt entre 4 y 31. |
| `PORT` | No | `8080` | Puerto interno de la API. |
| `TEST_DATABASE_URL` | Integración | — | DSN con permiso para crear una base temporal. |

Para Compose también se usan `POSTGRES_DB`, `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_PORT` y `APP_PORT`. El archivo [`.env.example`](.env.example) contiene únicamente valores de ejemplo; no se cargan secretos reales al repositorio.

## Arranque con Docker

```bash
cp .env.example .env
# Reemplazar POSTGRES_PASSWORD y JWT_SECRET en .env
docker compose up --build
```

Compose espera el healthcheck de PostgreSQL, ejecuta migraciones, aplica el seed idempotente y finalmente inicia la API. Verificación:

```bash
curl http://localhost:8080/healthz
# ok
```

GraphQL Playground queda disponible en `http://localhost:8080/` y el endpoint en `http://localhost:8080/query`.

Para detener los contenedores sin borrar datos:

```bash
docker compose down
```

## Arranque local

Con PostgreSQL en ejecución, define `DATABASE_URL` y las variables JWT. El proyecto no carga `.env` automáticamente en el proceso local.

```bash
go run ./cmd/migrate up
go run ./cmd/seed
go run ./cmd/api
```

## Migraciones y seed

Las migraciones goose están versionadas en `migrations/` y se embeben en el binario de migración.

```bash
go run ./cmd/migrate status
go run ./cmd/migrate up
go run ./cmd/migrate down
go run ./cmd/seed
```

Dentro del entorno Docker:

```bash
docker compose run --rm --entrypoint /app/migrate migrate status
docker compose run --rm --entrypoint /app/migrate migrate up
docker compose run --rm seed
```

El seed usa UUID fijos y `ON CONFLICT`, por lo que puede aplicarse varias veces sin duplicar productos ni reiniciar su stock.

## Tests, generación y lint

```bash
make generate          # regenera gqlgen
make test              # unitarios
make test-race         # unitarios con detector de carreras
make vet               # go vet
make lint              # golangci-lint
```

Sin Go instalado en el host se pueden ejecutar los unitarios y lint mediante Docker:

```bash
make test-docker
make lint-docker
```

Los tests de integración crean una base con nombre aleatorio, ejecutan las migraciones y la eliminan al terminar. `TEST_DATABASE_URL` debe apuntar a una instancia PostgreSQL en la que el usuario pueda crear bases:

```bash
export TEST_DATABASE_URL='postgres://postgres:password@localhost:5432/postgres?sslmode=disable'
make test-integration
```

Cubren repositorios, filtros y batches, commit y rollback de órdenes, restauración única de stock, ownership y dos órdenes concurrentes compitiendo por una sola unidad.

## Autenticación

`register` y `login` son públicas. Todas las consultas y mutaciones restantes requieren:

```http
Authorization: Bearer <token>
```

El middleware verifica firma HS256, issuer y expiración, y almacena una identidad tipada en el contexto. Los IDs de usuario nunca se aceptan desde inputs GraphQL.

Los ejemplos siguientes usan:

```bash
API=http://localhost:8080/query
```

### Register

```bash
curl -s "$API" -H 'Content-Type: application/json' -d '{
  "query": "mutation Register($input: RegisterInput!) { register(input: $input) { token expiresAt user { id email createdAt } } }",
  "variables": {"input": {"email": "buyer@example.com", "password": "secure-pass"}}
}'
```

### Login

```bash
curl -s "$API" -H 'Content-Type: application/json' -d '{
  "query": "mutation Login($input: LoginInput!) { login(input: $input) { token expiresAt user { id email } } }",
  "variables": {"input": {"email": "buyer@example.com", "password": "secure-pass"}}
}'
```

Guarda el `token` devuelto:

```bash
TOKEN='<token-devuelto>'
```

### Products y product

```bash
curl -s "$API" -H 'Content-Type: application/json' -H "Authorization: Bearer $TOKEN" -d '{
  "query": "query Products($filter: ProductFilter, $page: Int!, $size: Int!) { products(filter: $filter, page: $page, pageSize: $size) { nodes { id name price stock } pageInfo { page pageSize totalCount totalPages } } }",
  "variables": {"filter": {"name": "keyboard", "minPrice": 100}, "page": 1, "size": 10}
}'
```

```bash
curl -s "$API" -H 'Content-Type: application/json' -H "Authorization: Bearer $TOKEN" -d '{
  "query": "query Product($id: ID!) { product(id: $id) { id name price stock } }",
  "variables": {"id": "10000000-0000-4000-8000-000000000001"}
}'
```

### CreateOrder

```bash
curl -s "$API" -H 'Content-Type: application/json' -H "Authorization: Bearer $TOKEN" -d '{
  "query": "mutation CreateOrder($input: CreateOrderInput!) { createOrder(input: $input) { id total status createdAt user { email } items { quantity unitPrice product { id name stock } } } }",
  "variables": {"input": {"items": [{"productId": "10000000-0000-4000-8000-000000000001", "quantity": 2}]}}
}'
```

El servidor rechaza productos repetidos en la misma solicitud. Las cantidades, precio histórico y total se validan o calculan del lado servidor.

### MyOrders

```bash
curl -s "$API" -H 'Content-Type: application/json' -H "Authorization: Bearer $TOKEN" -d '{
  "query": "query { myOrders(page: 1, pageSize: 20) { nodes { id total status createdAt user { email } items { quantity unitPrice product { id name } } } pageInfo { totalCount totalPages } } }"
}'
```

### Order

```bash
curl -s "$API" -H 'Content-Type: application/json' -H "Authorization: Bearer $TOKEN" -d '{
  "query": "query Order($id: ID!) { order(id: $id) { id total status items { quantity product { name } } } }",
  "variables": {"id": "<order-id>"}
}'
```

### CancelOrder

```bash
curl -s "$API" -H 'Content-Type: application/json' -H "Authorization: Bearer $TOKEN" -d '{
  "query": "mutation Cancel($id: ID!) { cancelOrder(id: $id) { id status total items { quantity product { id stock } } } }",
  "variables": {"id": "<order-id>"}
}'
```

Solo el propietario puede consultar o cancelar una orden, y solo una orden `PENDING` puede cancelarse.

## Errores GraphQL

Los errores de dominio se reconocen con `errors.Is`/`errors.As`. La respuesta no incluye SQL, secretos ni stack traces:

```json
{
  "errors": [{
    "message": "There is not enough stock for this order.",
    "extensions": {
      "code": "INSUFFICIENT_STOCK",
      "message": "There is not enough stock for this order."
    }
  }]
}
```

| Código | Significado |
|---|---|
| `UNAUTHORIZED` | Token ausente o identidad no disponible. |
| `INVALID_INPUT` | Input o UUID inválido. |
| `EMAIL_ALREADY_EXISTS` | Email ya registrado. |
| `INVALID_CREDENTIALS` | Login incorrecto. |
| `USER_NOT_FOUND` | Usuario inexistente. |
| `PRODUCT_NOT_FOUND` | Producto inexistente. |
| `INSUFFICIENT_STOCK` | Stock menor que la cantidad solicitada. |
| `ORDER_NOT_FOUND` | Orden inexistente. |
| `ORDER_NOT_OWNED` | La orden pertenece a otro usuario. |
| `ORDER_NOT_PENDING` | La orden ya no puede cancelarse. |
| `INTERNAL_ERROR` | Error inesperado con mensaje público seguro. |

## Decisión transaccional

`OrderRepository` expone `CreateAtomic` y `CancelAtomic`; el caso de uso nunca recibe `pgx.Tx`.
Cada creación bloquea todos los productos con `SELECT ... FOR UPDATE` en orden UUID, valida el conjunto completo y después persiste orden, ítems y stock.
La cancelación bloquea la orden y sus productos, comprueba propietario y estado `PENDING`, cambia el estado y restaura stock en el mismo commit.
Cualquier fallo provoca rollback; el bloqueo de la orden garantiza que una cancelación repetida no restaure stock dos veces.

## DataLoader

El middleware crea un par de loaders nuevo para cada petición GraphQL. `Order.user` agrupa UUIDs mediante `UserRepository.FindByIDs`, y `OrderItem.product` hace lo mismo con `ProductRepository.FindByIDs`. Cada batch devuelve resultados en el orden exacto de las claves, genera errores tipados para IDs ausentes y su caché nunca se comparte entre peticiones o usuarios.

## Limitaciones conocidas

- No hay refresh tokens; la expiración del access token es configurable.
- La API asume una sola moneda y no modela código de moneda.
- `CONFIRMED` forma parte del dominio, pero no existe aún una operación para confirmar órdenes.
- La paginación es por offset; para volúmenes altos convendría cursor pagination.
- Los valores GraphQL se presentan como `Float` por compatibilidad con el contrato solicitado, aunque dominio y PostgreSQL trabajan exclusivamente en centavos enteros.

