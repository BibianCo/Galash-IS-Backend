# Servicios

Registro compartido backend <-> front. Diseno objetivo:
`planificacion_modulos_y_endpoints_galash_is_2026.md` (contrato).
Desviaciones: `docs/mapeo_estado_vs_contrato.md`. Mantenimiento y handoff:
`AGENTS.md` -> Shared contract.

Columnas: `Contrato` = modulo del contrato, `-` = fuera de contrato (motivos al
pie). `Uso` = consumo del front: `[ ]` sin usar, `[x]` usado. Todo endpoint del
contrato ausente de esta tabla NO existe: no construir UI que lo llame; si la
tarea lo necesita, reportar bloqueo. Marcar `[x]` solo al consumir. Agregar
filas o marcar disponible solo con registro/handoff del backend.

## Auth (Go, `:8080`)

Sesion por cookie HttpOnly. `POST /auth/register` crea o sincroniza la cuenta,
independiente de las solicitudes del M3. Requiere `Authorization: Bearer
<FIREBASE_ID_TOKEN>` y `{"nombre","apellido","tipo_dni","dni","email",
"fecha_nacimiento","telefono"}` obligatorios (`fecha_nacimiento` en `AAAA-MM-DD`)
más `codigo_estudiantil` y `correo_institucional` (`@uptc.edu.co`) opcionales; sin
password ni rol, email igual al token. `409` si `dni`, `codigo_estudiantil`, `email`
o `correo_institucional` ya son de otra cuenta. El rol nuevo es `visitante` y el
re-registro conserva el rol existente. `GET /users/me` devuelve además
`institutional_email`, `document_type`, `document_number`, `student_code`,
`birth_date` y `phone` para prellenar formularios, y `managed_seedbed_ids`
(semilleros que el usuario dirige o en los que es delegado; `[]` si ninguno)
y `photo_url` (enlace de la imagen de perfil; `""` si no hay).
`PUT /users/me/photo` con `{"photo_url":"https://..."}` guarda ese enlace
en el usuario de la sesión: `200` `{"photo_url":...}`, `400` JSON o URL
inválida (solo `http`/`https` absoluta, máx. 2048), `401` sin sesión.
`GET /auth/register/matches` (Bearer Firebase) devuelve
`{"matches":[{"id","name","role"}]}` con integrantes importados del SGI sin
reclamar que coinciden con el correo verificado `primernombre.apellido[NN]@uptc.edu.co`;
lista vacía en otro caso, `401` token inválido. Usar tras `403 REGISTRATION_REQUIRED`
para preguntar "¿Eres X?". Si confirma, `POST /auth/register` con `claim_id`
vincula esa cuenta (conserva rol y perfil); `409` si no coincide o ya fue reclamada.
Con identidad no verificada (p. ej. gmail), `?correo_institucional=` deriva el
nombre del correo declarado y devuelve las mismas coincidencias; la elección viaja
como `link_id` en `POST /auth/register` (excluyente con `claim_id`, `400` si llegan
ambos): crea la cuenta y una solicitud `Radicada` que el Admin lista en
`GET /admin/link-requests` (`?estado=` opcional) y resuelve en
`PATCH /admin/link-requests/{id}/status` con `{"estado","observacion"}`
(observación obligatoria; `403` sin rol admin, `404` si no existe). Aprobar fusiona:
la cuenta importada conserva id, rol, semillero y trayectoria, recibe la identidad
del solicitante, y la cuenta nueva queda inactiva; ambas resoluciones notifican por
`notificaciones`. `409` si la importada ya fue reclamada o el solicitante no existe.

`POST /registration-requests` (Únete) exige sesión (`401` sin ella) y
`seedbedId` obligatorio (`400` si falta o no existe). No envía
`nombre`, `cc`, `telefono` ni `fechaNacimiento`: salen de la cuenta. `cod` es
opcional (vacío se ignora; con valor actualiza la cuenta, `409` si es de otra).
`400` si falta un campo académico o la cuenta no tiene documento, teléfono o
fecha de nacimiento. Rutas en `internal/adapters/inbound/http/handler.go`.

| Metodo | Ruta | Descripcion | Contrato | Uso |
|---|---|---|---|---|
| GET | `/health` | salud y bd | - | [ ] |
| POST | `/auth/register` | alta por token (`claim_id` o `link_id` opcional, excluyentes) | M1 | [x] |
| GET | `/auth/register/matches` | integrantes SGI que coinciden con el correo (verificado o `correo_institucional` declarado) | M1 | [x] |
| POST | `/auth/sessions` | crea sesion | M1 | [x] |
| DELETE | `/auth/sessions/current` | cierra sesion | M1 | [x] |
| GET | `/users/me` | perfil y roles | M1 | [x] |
| PATCH | `/users/me` | edita datos propios: teléfono, fecha nacimiento, correo institucional (`@uptc.edu.co`), área, formación, orcid, cvlac, google_scholar, visibilidad | M1 | [ ] |
| PUT | `/users/me/photo` | guarda URL de foto de perfil | M1 | [x] |
| PUT | `/users/{userId}/photo` | Admin reemplaza o quita (`""`) la URL de foto de otra cuenta | M1 | [x] |
| GET | `/members` | dir. publico | M5 | [x] |
| POST | `/members` | crea perfil | M5 | [ ] |
| GET | `/members/{id}` | detalle público/privado autorizado | M5 | [x] |
| PATCH | `/members/{id}` | edita perfil; `cvlac` `""` quita el enlace | M5 | [ ] |
| PATCH | `/members/{id}/status` | activa o desactiva perfil | M5 | [x] |
| GET | `/members/{id}/publications` | publicaciones visibles | M5 | [x] |
| GET | `/admin/members` | listado admin completo; filtro `q` opcional | M11 | [x] |
| PUT | `/users/roles` | alias rol | - | [ ] |
| PUT | `/users/{userId}/roles` | asigna rol (id = Firebase UID) | M11 | [x] |
| GET | `/seedbeds` | lista | M2 | [x] |
| POST | `/seedbeds` | crea | M2 | [x] |
| GET | `/seedbeds/{id}` | detalle | M2 | [x] |
| GET | `/seedbeds/{id}/space` | vista compuesta | M2 | [x] |
| PATCH | `/seedbeds/{id}` | edita | M2 | [x] |
| PATCH | `/seedbeds/{id}/visibility` | estado | M2 | [x] |
| GET | `/seedbeds/{id}/members` | integrantes | M2 | [x] |
| POST | `/seedbeds/{id}/members` | vincula | M2 | [x] |
| DELETE | `/seedbeds/{id}/members/{userId}` | retiro (quita delegación) | M2 | [x] |
| PUT | `/seedbeds/{id}/delegates` | reemplaza delegados (0-2), director o Admin | M2 | [x] |
| POST | `/registration-requests` | radica solicitud de la cuenta en sesión | M3 | [x] |
| GET | `/registration-requests/{id}/status` | consulta propia con token/sesión | M3 | [x] |
| GET | `/admin/registration-requests` | lista; Admin todas, director/delegado las de sus semilleros | M3 | [x] |
| GET | `/admin/registration-requests/{id}` | detalle e historial; Admin o gestor del semillero | M3 | [x] |
| PATCH | `/admin/registration-requests/{id}/status` | actualiza estado; Admin o gestor del semillero | M3 | [x] |
| GET | `/admin/link-requests` | solicitudes de vinculación con cuentas importadas (`?estado=` opcional); solo Admin | M1 | [x] |
| PATCH | `/admin/link-requests/{id}/status` | aprueba (fusiona cuentas) o rechaza una vinculación; solo Admin | M1 | [x] |
| GET | `/seedbeds/{seedbedId}/activities` | lista actividades | M4 | [x] |
| POST | `/seedbeds/{seedbedId}/activities` | registra actividad | M4 | [x] |
| GET | `/activities/{id}` | detalle de actividad | M4 | [x] |
| PATCH | `/activities/{id}` | modifica actividad | M4 | [x] |
| GET | `/projects` | lista proyectos (`seedbedId` `""` = proyecto del grupo, sin semillero; solo Admin lo modifica). Cada proyecto trae `responsibles` y `members` `[{id,name}]` para mostrar nombres sin consultar `/members`; `progress` se omite para Visitante o sin sesión y se incluye para Estudiante, Docente y Admin | M4 | [x] |
| POST | `/projects` | registra proyecto | M4 | [x] |
| GET | `/projects/{id}` | detalle de proyecto; `progress` se omite para Visitante o sin sesión y se incluye para Estudiante, Docente y Admin | M4 | [x] |
| PATCH | `/projects/{id}` | modifica proyecto; `updatedAt` opcional, `409` si cambió | M4 | [x] |
| PATCH | `/projects/{id}/progress` | actualiza avance | M4 | [x] |
| GET | `/projects/progress` | resumen de avance | M4 | [x] |
| GET | `/projects/{id}/history` | historial de proyecto | M4 | [x] |
| GET | `/research-proposals` | lista propuestas | M4 | [ ] |
| POST | `/research-proposals` | registra propuesta | M4 | [ ] |
| GET | `/research-proposals/{id}` | detalle de propuesta | M4 | [ ] |
| PATCH | `/research-proposals/{id}` | modifica propuesta | M4 | [ ] |
| POST | `/research-proposals/{id}/convert-to-project` | convierte propuesta aprobada | M4 | [ ] |
| POST | `/seedbeds/{seedbedId}/reviews` | crea reseña | M4 | [x] |
| GET | `/seedbeds/{seedbedId}/reviews` | reseñas publicadas (público; `404` si el semillero no es público) | M4 | [x] |
| GET | `/admin/seedbed-reviews` | lista reseñas | M4 | [x] |
| PATCH | `/admin/seedbed-reviews/{id}/moderation` | modera reseña | M4 | [x] |
| GET | `/events` | agenda pública filtrable; Admin autenticado ve todos los estados | M6 | [x] |
| POST | `/events` | crea evento en borrador | M6 | [x] |
| GET | `/events/{id}` | detalle publicado/autorizado | M6 | [x] |
| PATCH | `/events/{id}` | edita evento; `updatedAt` opcional, `409` si cambió | M6 | [x] |
| POST | `/events/{id}/publish` | publica evento | M6 | [x] |
| POST | `/events/{id}/cancel` | cancela evento | M6 | [x] |
| POST | `/events/{id}/hide` | oculta evento | M6 | [x] |
| GET | `/content/pages` | páginas institucionales publicadas | M7 | [x] |
| GET | `/content/pages/{slug}` | página institucional publicada | M7 | [ ] |
| GET | `/admin/content/pages` | páginas públicas y borradores | M7 | [x] |
| POST | `/admin/content/pages` | crea página en borrador | M7 | [x] |
| PATCH | `/admin/content/pages/{id}` | edita página y sanitiza contenido | M7 | [x] |
| POST | `/admin/content/pages/{id}/publish` | publica página vigente | M7 | [x] |
| GET | `/announcements` | comunicados publicados, borradores propios y todos los borradores para Admin; lectura propia | M8 | [x] |
| POST | `/announcements` | crea comunicado con adjuntos permitidos | M8 | [x] |
| GET | `/announcements/{id}` | detalle y adjuntos autorizados | M8 | [x] |
| PATCH | `/announcements/{id}` | edita comunicado en borrador | M8 | [x] |
| POST | `/announcements/{id}/publish` | publica comunicado | M8 | [x] |
| POST | `/announcements/{id}/read-confirmations` | confirma lectura idempotente | M8 | [x] |
| GET | `/announcements/{id}/read-status` | trazabilidad por docente para autor/admin | M8 | [x] |
| GET | `/internal-calendar/events` | agenda interna por rango, vista y semillero | M9 | [x] |
| POST | `/internal-calendar/events` | crea reunión, tutoría o hito | M9 | [x] |
| GET | `/internal-calendar/events/{id}` | detalle y participantes autorizado | M9 | [x] |
| PATCH | `/internal-calendar/events/{id}` | actualiza evento o participantes | M9 | [x] |
| DELETE | `/internal-calendar/events/{id}` | cancela lógicamente conservando trazabilidad | M9 | [x] |
| GET | `/links` | enlaces oficiales visibles para público; Admin activo consulta todos los estados, con filtro por categoría y orden | M10 | [x] |
| POST | `/links` | crea enlace oficial validando URL externa | M10 | [x] |
| PATCH | `/links/{id}` | actualiza enlace oficial y registra historial | M10 | [x] |
| PATCH | `/links/{id}/status` | activa, desactiva u oculta enlace sin borrar historial | M10 | [x] |
| GET | `/audit-logs` | consulta bitácora filtrable por actor, acción, entidad y periodo; Admin | M12 | [x] |
| POST | `/files` | carga multipart segura asociada a una entidad | M13 | [x] |
| GET | `/files/{id}` | descarga autorizada de un archivo adjunto | M13 | [x] |

Payloads M4 en camelCase (`id`, `seedbedId`, `responsibleIds`, `memberIds`,
`progress`, ...). `GET /research-proposals/{id}` incluye `history` y
`projectId` (null hasta convertir); el estado de una propuesta solo lo cambia
`Docente`/`Admin`. Los `PATCH` de M4 son parciales: los campos omitidos
conservan su valor. `GET /research-proposals` devuelve todas a
`Docente`/`Admin` y solo propias o como responsable a `Estudiante`.
`GET /seedbeds/{seedbedId}/reviews` responde `{"reviews":[{id,seedbedId,authorName,text,createdAt}]}` sin `authorId` ni nota de moderación.
`GET /admin/seedbed-reviews` lista `pendiente` salvo `?status=`. Ids
malformados o semillero inexistente responden `404`. En `POST
/seedbeds/{seedbedId}/activities`, `status` es opcional si hay `date`: se
calcula (`próxima`, `en curso`, `finalizada`).

Director y delegados (relaciones, no roles): el director es el
`responsibleTeacherId`; puede designar hasta 2 delegados entre integrantes
activos con `PUT /seedbeds/{id}/delegates` `{"userIds":[...]}` (`204`; `400`
lista inválida, `403` si no es director/Admin). `GET /seedbeds/{id}/members`
marca `delegate: true`. Director y delegados gestionan solicitudes (M3),
actividades (M4), eventos de su semillero (M6) y cronograma (M9, sin
implementar). Aprobar una solicitud inscribe al solicitante como integrante
activo del semillero; un `visitante` pasa a `estudiante` y otros roles se conservan
(Admin asigna `docente` a mano). Una solicitud la decide el primero que la procese; si otro ya
cambió el estado responde `400`. Sin permiso: `403`.

M2: los semilleros incluyen `topics` (máx. 4 `{title, phrase}`); en `PATCH
/seedbeds/{id}` omitirlo conserva los temas. `GET /admin/members` responde
`{"users": [...]}`, lista todas las cuentas sin `q` e incluye inactivas; `q` filtra opcionalmente por nombre o correo.

M5: `GET /members` y `GET /members/{id}` incluyen `photo_url` (enlace de `PUT /users/me/photo`; `""` si no hay), dato público mostrado en el directorio y en el detalle del integrante.

M6 usa `title`, `description`, `type`, `startAt`, `endAt`, `venue`, `meetingUrl`,
`imageUrl` y `registrationUrl`. Las fechas son RFC3339; los estados son
`borrador`, `publicado`, `oculto` y `cancelado`. La agenda pública solo muestra
`publicado`; `status=proximo` y `status=vencido` permiten separar eventos según
la fecha de inicio. `POST /events` acepta `seedbedId` opcional (fijo tras
crearlo; `400` si no existe). Sin `seedbedId` crea `Docente` o `Admin`; con
él, solo `Admin` o director/delegado de ese semillero. Administran el evento:
`Admin`, el docente organizador o director/delegado del semillero del evento.

M9 usa `seedbedId`, `type` (`reunion`, `tutoria` o `hito`), `title`, `description`,
`startAt`, `endAt` y `participantIds`. Las fechas son RFC3339. Los estudiantes
solo consultan eventos del semillero al que pertenecen; el director o un
delegado del semillero (o Admin) crean, actualizan y cancelan (`403` en otro
caso). Un solape de horario de un participante responde `409`. La eliminación
es lógica y conserva historial.

Fuera de contrato: `- /health` infraestructura · `- /users/roles` alias de
`PUT /users/{userId}/roles`. `GET /admin/members` sin `q` devuelve la lista completa, sin el límite de resultados de una búsqueda filtrada. Requiere sesión Admin (`401` sin sesión, `403` para otros roles).

## PostgreSQL (Docker, host `5433`)

`database/init.sql` al crear el volumen; vars en `database/.env.example`.

## Ejecucion (backend)

`.env` en la raiz (ver `deploy/auth/.env.example`). `go mod tidy && go run .`
(Auth) o `docker compose up -d --build` (todo). Credencial de Firebase: nunca
al repositorio. Front consume via proxy `/api` -> `http://localhost:8080`.

## Pendiente en contrato (sin implementar)

M1: password-recovery-requests, password-resets (S) | M4 actividades/proyectos/
propuestas/resenas: 19 | M5 completado | M6
eventos: 7 | M7 contenidos: 6 | M8 comunicados: 7 | M9 cronograma: 5 | M10
enlaces: 4 | M11 roles: 6 (roles, permissions, GET users/{userId}/roles,
users/me/dashboard) | M12: audit-logs | M13 files: 2

M3: `tituloMaximoNivelEstudio` es opcional en `POST /registration-requests`: puede omitirse o enviarse vacío.

Panel del líder: solicitudes usan seedbedId; eventos nuevos incluyen seedbedId fijo y solo se gestionan los creados durante la visita. No se consume el listado global de eventos/proyectos para el líder. Semillero, integrantes, delegados y actividades usan los servicios existentes con el id del semillero verificado.


Proyectos M4: únicos estados admitidos `Activo` y `Finalizado`; creación y conversión de propuestas en `Activo`. `Radicado` rechazado con 400. Aplicar `database/migrations/017_project_statuses.sql` antes de desplegar el backend; conserva avance y registra conversiones de estado en historial.

Archivos M13: POST /files usa multipart con file, entityType y entityId de entidad existente; 10 MiB por archivo. Responde metadatos con id/name/contentType/size. GET /files/{id} devuelve binario autorizado por sesión. Comunicados: primero se guarda borrador, se sube con entityType=announcement y se asocia cada archivo por PATCH /announcements/{id} en attachments [{name,url absoluta del GET configurado}]. Tipos PDF/DOC/DOCX/XLS/XLSX; máximo 10 adjuntos en un comunicado. Frontend usa selector múltiple y descarga Blob con credenciales, conservando enlaces externos.

Gestión institucional M7/M10: el panel Admin → Contenido integra páginas (lista/alta/edición/publicación) y enlaces (lista/alta/edición/estado), con vista previa. Nosotros consume GET /content/pages y GET /links y muestra solo páginas publicadas y enlaces activos/visibles con URL válida. GET /content/pages/{slug} queda disponible sin consumo individual. Páginas publicadas se actualizan al guardar; no existe despublicación. Cuerpos y respuestas documentados en las secciones M7/M10 del contrato, sin modificar endpoints del servidor.
