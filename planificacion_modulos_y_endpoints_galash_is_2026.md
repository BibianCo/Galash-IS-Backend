# Planificación de módulos y endpoints — GALASH IS 2026

## 1. Propósito

Esta propuesta organiza las historias de usuario en módulos funcionales y define un catálogo inicial de servicios HTTP (API REST). Los endpoints son una base para estimar y diseñar la primera versión; no representan una implementación definitiva.

## 2. Convenciones de la API

- Prefijo sugerido: `/api/v1`.
- Formato de intercambio: JSON; cargas de archivos mediante `multipart/form-data`.
- Las operaciones protegidas validan sesión y permisos en el backend. Ocultar una acción en la interfaz no reemplaza esa validación.
- Las listas aceptan paginación (`page`, `pageSize`) y filtros documentados por módulo.
- Las fechas se envían en formato ISO 8601 y se almacenan con zona horaria definida por el sistema.
- Se recomienda sesión mediante cookie segura `HttpOnly`, `Secure` y `SameSite`; las credenciales y tokens nunca se exponen en registros.
- Los cambios de estado relevantes conservan actor, fecha e historial. Desactivar u ocultar no implica borrar información histórica.
- **Prioridad:** Must = primera versión; Should = versión posterior; Could = mejora deseable.
- **Roles del sistema:** `Visitante`, `Estudiante`, `Docente` y `Admin`. No se crearán roles adicionales para representar coordinadores, directores o responsables.
- **Visitante:** consulta la información pública y, con cuenta registrada y sesión iniciada, puede enviar solicitudes de registro.
- **Estudiante:** consulta los semilleros y la información autorizada de sus actividades, proyectos y membresías.
- **Docente:** puede ser responsable de semilleros y gestionar la información académica dentro del alcance autorizado.
- **Admin:** administra globalmente usuarios, semilleros, contenidos, permisos y auditoría.
- **Acceso:** cada endpoint indica uno o más de estos roles. Además del rol, el backend debe validar el contexto, por ejemplo, que el `Docente` sea responsable del semillero.
- **Director y delegados (relaciones, no roles):** el director de un semillero es su docente responsable (`responsibleTeacherId`). El director (o `Admin`) puede designar hasta 2 delegados entre los integrantes activos del semillero (`Estudiante` o `Docente` con cuenta activa). Director y delegados son los *gestores* del semillero: atienden sus solicitudes de registro, eventos, cronograma interno y actividades. Los delegados no editan el semillero, sus integrantes ni sus delegados. Retirar a un integrante le quita la delegación.

## 3. Módulos funcionales

### Módulo 1. Autenticación y sesión

**Objetivo:** registrar cuentas, controlar el inicio y cierre de sesión y recuperar el acceso de forma segura.

| Método | Endpoint | Descripción | Prioridad / acceso | Historias |
|---|---|---|---|---|
| `POST` | `/auth/register` | Crea o sincroniza la cuenta local desde una identidad Firebase válida; no crea una solicitud del Módulo 3. | Must / Identidad Firebase válida | — |
| `GET` | `/auth/register/matches` | Antes del alta, lista los integrantes importados del SGI que coinciden con el correo institucional verificado de la identidad Firebase, para preguntar "¿Eres esta persona?". | Must / Identidad Firebase válida | — |
| `GET` | `/admin/link-requests` | Lista las solicitudes de vinculación con cuentas importadas del SGI, con filtro opcional por estado. | Must / `Admin` | — |
| `PATCH` | `/admin/link-requests/{id}/status` | Aprueba o rechaza una solicitud de vinculación; al aprobar, la identidad del solicitante pasa a la cuenta importada. | Must / `Admin` | — |
| `POST` | `/auth/sessions` | Valida credenciales de una cuenta activa y crea la sesión. Ante credenciales inválidas devuelve un mensaje genérico. | Must / Visitante | HU-AUTH-01 |
| `DELETE` | `/auth/sessions/current` | Invalida la sesión actual. | Must / Estudiante, Docente o Admin | HU-AUTH-02 |
| `GET` | `/users/me` | Devuelve el perfil mínimo (incluidos los datos básicos del alta) y los roles y permisos efectivos del usuario autenticado. | Must / Estudiante, Docente o Admin | HU-AUTH-01, HU-TR-02 |
| `PUT` | `/users/me/photo` | Guarda el enlace (URL) de la imagen de perfil del usuario autenticado; reemplaza el anterior. | Must / Estudiante, Docente o Admin | — |
| `PATCH` | `/users/me` | Edita datos personales no identitarios del perfil propio: `phone`, `birth_date`, `institutional_email`, `area`, `formation`, `orcid`, `cvlac`, `google_scholar`, `visible_publicly`. Campo omitido no cambia; `""` limpia el valor. `institutional_email` no vacío debe pertenecer al dominio `@uptc.edu.co`; `cvlac` y `google_scholar` deben ser URL http(s). No modifica identidad de acceso, rol, estado ni semilleros. | Must / Estudiante, Docente o Admin | — |
| `PUT` | `/users/{userId}/photo` | Reemplaza o quita el enlace (URL) de la imagen de perfil de otra cuenta; solo se almacena el enlace. | Must / Admin | — |
| `POST` | `/auth/password-recovery-requests` | Solicita recuperación por correo; la respuesta no revela si el correo está registrado. | Should / Visitante | HU-AUTH-03 |
| `POST` | `/auth/password-resets` | Cambia la contraseña con un token vigente, de un solo uso. | Should / Visitante con token | HU-AUTH-03 |

**Alta de cuenta independiente de solicitudes:** `POST /auth/register` requiere `Authorization: Bearer <FIREBASE_ID_TOKEN>` y un cuerpo JSON con `nombre`, `apellido`, `tipo_dni`, `dni`, `email`, `fecha_nacimiento` (`AAAA-MM-DD`) y `telefono` (todos obligatorios), y `codigo_estudiantil` y `correo_institucional` opcionales (vacíos se ignoran); `email` debe coincidir con el correo verificado del token (Google), ignorando mayúsculas y minúsculas y espacios exteriores. Si `correo_institucional` se envía no vacío, debe ser un correo válido del dominio `@uptc.edu.co` (normalizado a minúsculas; se almacena asociado a la cuenta sin envío de correo de verificación y no habilita vinculación automática SGI). No acepta contraseña ni rol. Una cuenta nueva recibe el rol `visitante`; repetir el alta sincroniza los datos de perfil y conserva el rol existente. Responde `201` con `{"id":"<user-id>","firebase_uid":"<firebase-uid>"}`. Errores: `400` para JSON inválido, perfil incompleto/correo distinto, `correo_institucional` inválido o fecha inválida, `401` para Bearer ausente o token inválido/revocado, `409` si el `dni`, el `codigo_estudiantil`, el `email` o el `correo_institucional` ya pertenecen a otra cuenta y `500` si falla el guardado; formato de error `{"error":"<mensaje>"}`.

**Vinculación con integrantes importados del SGI:** `GET /auth/register/matches` requiere `Authorization: Bearer <FIREBASE_ID_TOKEN>` y responde `200` con `{"matches":[{"id":"<user-id>","name":"<nombre completo>","role":"<rol del integrante>"}]}`. La lista solo tiene elementos si el token trae el correo verificado (`email_verified`) con dominio `uptc.edu.co` y forma `primernombre.apellido` seguida opcionalmente de dos dígitos; un integrante importado sin reclamar coincide cuando su nombre contiene ese primer nombre (o varios nombres consecutivos escritos juntos, como `anamaria` para "Ana María") y ese apellido, ignorando mayúsculas y tildes. En cualquier otro caso la lista llega vacía. Errores: `401` para Bearer ausente o token inválido/revocado y `500` si falla la consulta. `POST /auth/register` acepta además `claim_id` opcional con el `id` de una coincidencia: el backend recalcula la coincidencia, convierte esa cuenta importada en la cuenta de la identidad Firebase con los datos del alta y conserva su rol importado y su perfil de investigador; responde `201` como el alta normal y `409` si el `claim_id` no coincide con la identidad, ya fue reclamado o la identidad ya tiene cuenta.

**Vinculación mediada por administrador (identidad sin `@uptc.edu.co` verificado):** cuando el correo del token no es `@uptc.edu.co` verificado (p. ej. una cuenta personal de Google), `GET /auth/register/matches` acepta el parámetro opcional `correo_institucional`: si es un correo `@uptc.edu.co` válido con forma `primernombre.apellido` seguida opcionalmente de dos dígitos, devuelve con la misma regla de coincidencia por nombre las cuentas importadas sin reclamar, y `{"matches":[]}` en cualquier otro caso. El alta acepta entonces `link_id` opcional con el `id` de una coincidencia así obtenida: el backend recalcula la coincidencia a partir del `correo_institucional` enviado, crea la cuenta normalmente y radica una solicitud de vinculación en estado `Radicada`; nunca fusiona directo con un correo no verificado y una cuenta solo puede tener una solicitud `Radicada` a la vez (repetir el alta no duplica la solicitud). Responde `201` como el alta normal, `400` si se envían `claim_id` y `link_id` juntos, y `409` si el `link_id` no coincide con el `correo_institucional` o la cuenta importada ya tiene una solicitud pendiente de otro usuario. `GET /admin/link-requests` (sesión `Admin`) responde `200` con `{"requests":[{"id","user_id","user_name","user_email","imported_id","imported_name","imported_role","institutional_email","status","observation","created_at"}]}` ordenadas por fecha descendente, filtrable con `?estado=` (`Radicada`, `Aprobada` o `Rechazada`); `401` sin sesión y `403` para otros roles. `PATCH /admin/link-requests/{id}/status` (sesión `Admin`) con cuerpo `{"estado":"Aprobada"|"Rechazada","observacion":"<obligatoria>"}` resuelve la solicitud: `Aprobada` traslada en una sola transacción la identidad de acceso (`firebase_uid`, correo y datos del alta) de la cuenta del solicitante a la cuenta importada — que conserva su `id`, rol, membresías, perfil de investigador e historial —, reasigna a la cuenta importada las membresías, solicitudes, sesiones, notificaciones, archivos y contenidos propios de la cuenta del solicitante, y deja esa cuenta solicitante inactiva y sin datos únicos como marca de fusión; `Rechazada` solo cierra la solicitud. Ambas resoluciones notifican en `notificaciones` a la cuenta que conserva el acceso. Responde `200` con la solicitud actualizada, `400` para JSON, estado, observación o transición inválidos (una solicitud `Radicada` solo puede aprobarse o rechazarse), `401` sin sesión, `403` si no es `Admin`, `404` si la solicitud no existe, `409` si la cuenta importada ya fue reclamada o el solicitante ya no existe, y `500` si falla el guardado; formato de error `{"error":"<mensaje>"}`.

**Perfil en `GET /users/me`:** además de `id`, `name`, `last_name`, `email`, `institutional_email`, `role` y `status`, devuelve `document_type`, `document_number`, `student_code`, `birth_date` (`AAAA-MM-DD`) y `phone`; un dato no registrado llega como cadena vacía. También devuelve `managed_seedbed_ids`: lista (posiblemente vacía) de ids de semilleros de los que el usuario es director o delegado activo; no incluye el acceso global de `Admin`. Incluye `photo_url`: enlace de la imagen de perfil (cadena vacía si no hay).

**Foto de perfil en `PUT /users/me/photo`:** requiere sesión activa y cuerpo JSON `{"photo_url":"<url>"}`; la URL debe ser absoluta `http` o `https` con host y de máximo 2048 caracteres. El enlace queda asociado al usuario de la sesión (nunca a un id enviado por el cliente) y reemplaza el anterior. Responde `200` con `{"photo_url":"<url>"}`. Errores: `400` para JSON inválido o URL inválida, `401` sin sesión o con sesión inválida/expirada y `500` si falla el guardado; formato de error `{"error":"<mensaje>"}`.

**Foto de una cuenta por Admin en `PUT /users/{userId}/photo`:** `userId` es el `id` de la cuenta (el mismo de `GET /members`). Requiere sesión `Admin` y cuerpo JSON `{"photo_url":"<url>"}`, con las mismas reglas de URL que `PUT /users/me/photo`; `""` quita la foto. Solo se guarda el enlace. Responde `200` con `{"photo_url":"<url>"}`. Errores: `400` para JSON inválido, `photo_url` ausente o URL inválida, `401` sin sesión o con sesión inválida/expirada, `403` si no es `Admin`, `404` si la cuenta no existe y `500` si falla el guardado; formato de error `{"error":"<mensaje>"}`.

**Autogestión del perfil en `PATCH /users/me`:** requiere sesión activa y cuerpo JSON con cualquier subconjunto de `{"phone":"<tel>","birth_date":"AAAA-MM-DD","institutional_email":"<correo@uptc.edu.co>","area":"<área>","formation":"<formación>","orcid":"<orcid>","cvlac":"<url>","google_scholar":"<url>","visible_publicly":true|false}`. Campo ausente conserva el valor; `""` lo deja vacío. `institutional_email` no vacío debe ser un correo válido del dominio `@uptc.edu.co` (normalizado a minúsculas); `cvlac` y `google_scholar` no vacíos deben ser URL absoluta `http`/`https`; `birth_date` no vacío debe ser fecha válida `AAAA-MM-DD`. Nunca modifica `firebase_uid`, nombre, apellido, correo de acceso (`email`), documento, código estudiantil, rol, estado ni asociación a semilleros. Responde `200` con el perfil completo del integrante (formato de `GET /members/{id}`). Errores `{error}`: `400` JSON inválido o dato inválido, `401` sin sesión o sesión inválida/expirada, `404` si la cuenta no existe, `409` si el correo institucional ya pertenece a otra cuenta y `500` si falla el guardado.

**Reglas clave:** las contraseñas se almacenan con hash seguro; las sesiones expiran y se revocan al cerrar sesión. Solo `Admin` puede asignar o retirar los cuatro roles permitidos.

### Módulo 2. Semilleros (entidad central)

**Objetivo:** crear, publicar y administrar los semilleros, que son la entidad central de la operación académica. Las actividades, proyectos, membresías y solicitudes relacionadas deben referenciar `seedbedId` y no duplicar los datos del semillero.

**Datos mínimos de `Semillero`:** `id`, `name`, `description`, `researchLine`, `objective`, `responsibleTeacherId`, `contactEmail`, `status`, `visibility`, `createdAt` y `updatedAt`. El docente responsable debe ser un usuario activo con rol `Docente`.

| Método | Endpoint | Descripción | Prioridad / acceso | Historias |
|---|---|---|---|---|
| `GET` | `/seedbeds` | Lista semilleros publicados; admite búsqueda, paginación y filtros por línea de investigación. `Admin` puede consultar también ocultos o inactivos. | Must / Visitante; vista completa para `Admin` | HU-SEM-02 |
| `POST` | `/seedbeds` | Crea un semillero en estado `Borrador`. Recibe nombre, descripción, línea, objetivo, docente responsable, contacto y `topics` opcional (hasta 4 temas `{title, phrase}`; `title` obligatorio, máx. 60 caracteres; `phrase` máx. 160); valida nombre único y responsable con rol `Docente`. Devuelve `201` e identificador. | Must / `Docente` o `Admin` | HU-SEM-01 |
| `GET` | `/seedbeds/{id}` | Consulta el detalle del semillero respetando su visibilidad. | Must / Visitante o rol autorizado | HU-SEM-02 |
| `PATCH` | `/seedbeds/{id}` | Actualiza los datos del semillero; si `topics` se omite, conserva los temas actuales. Registra actor y fecha del cambio. | Must / Docente responsable o `Admin` | HU-SEM-01 |
| `PATCH` | `/seedbeds/{id}/visibility` | Publica, oculta o marca inactivo el semillero sin eliminarlo. Estados mínimos: `Borrador`, `Publicado`, `Oculto` e `Inactivo`. | Must / Docente responsable o `Admin` | HU-SEM-01 |
| `GET` | `/seedbeds/{id}/space` | Devuelve la vista compuesta del semillero: propósito, responsable y resumen de actividades y proyectos, aplicando permisos a información privada. | Must / Visitante o rol autorizado | HU-SEM-02 |
| `GET` | `/seedbeds/{id}/members` | Consulta integrantes actuales; el historial de retiros queda restringido. Cada integrante incluye `delegate` (`true` si es delegado activo). | Must / Visitante según visibilidad; historial para `Docente` responsable o `Admin` | HU-SEM-02, HU-SEM-03 |
| `POST` | `/seedbeds/{id}/members` | Vincula un usuario existente con rol `Estudiante` o `Docente`; no crea roles internos adicionales. | Must / Docente responsable o `Admin` | HU-SEM-03 |
| `DELETE` | `/seedbeds/{id}/members/{userId}` | Registra la fecha de retiro y quita el acceso operativo (incluida la delegación), conservando el historial. | Must / Docente responsable o `Admin` | HU-SEM-03 |
| `PUT` | `/seedbeds/{id}/delegates` | Reemplaza los delegados del semillero. Cuerpo `{"userIds":["<user-id>"]}` con 0 a 2 ids distintos de integrantes activos con cuenta activa; lista vacía retira a todos. Responde `204`. Errores: `400` lista inválida (más de 2, repetidos o algún id no es integrante activo), `401` sin sesión, `403` si no es director ni `Admin`, `404` semillero inexistente. | Must / Docente responsable o `Admin` | HU-SEM-03 |

**Contrato de alta:** el servicio debe rechazar nombres duplicados, responsables inexistentes o usuarios que no tengan rol `Docente`. La respuesta debe incluir el `id`, el estado inicial y el `responsibleTeacherId` para que los demás módulos puedan establecer la relación con el semillero.

### Módulo 3. Solicitudes de registro de estudiantes

**Objetivo:** recibir solicitudes, permitir el seguimiento seguro del solicitante y soportar la revisión administrativa con trazabilidad.

| Método | Endpoint | Descripción | Prioridad / acceso | Historias |
|---|---|---|---|---|
| `POST` | `/registration-requests` | Registra una solicitud de la cuenta en sesión con sus datos y un `seedbedId` obligatorio validado contra un semillero existente (`400` si falta o no existe); estado inicial `Radicada`. Devuelve identificador y mecanismo seguro de seguimiento. | Must / Visitante con cuenta y sesión | HU-AUTH-04 |
| `GET` | `/registration-requests/{id}/status` | Consulta estado, fecha de actualización y observaciones autorizadas. Requiere credencial de seguimiento segura o sesión del solicitante. | Must / Visitante o `Estudiante` autorizado | HU-AUTH-05 |
| `GET` | `/admin/registration-requests` | Lista solicitudes con filtros por estado, fecha, semillero y responsable. `Admin` ve todas; director o delegado solo las de sus semilleros (lista vacía si no gestiona ninguno). | Must / `Admin`, director o delegado | HU-AUTH-06 |
| `GET` | `/admin/registration-requests/{id}` | Consulta detalle e historial de cambios de una solicitud. | Must / `Admin`, director o delegado del semillero de la solicitud | HU-AUTH-06 |
| `PATCH` | `/admin/registration-requests/{id}/status` | Actualiza estado, observaciones autorizadas y responsable; valida permisos y registra auditoría. | Must / `Admin`, director o delegado del semillero de la solicitud | HU-AUTH-05, HU-AUTH-06 |

**Datos de la solicitud:** `POST /registration-requests` requiere sesión; sin sesión válida responde `401`. Los datos personales (`nombre`, `cc`, `telefono`, `fechaNacimiento`) no se envían: se toman de la cuenta referenciada por `userId` y no se copian en la solicitud. `cod` es opcional: vacío se ignora y con valor actualiza el `codigo_estudiantil` de la cuenta (`409` si pertenece a otra cuenta). Obligatorios: `lugarNacimiento`, `direccionResidencia`, `linkCvLAC`, `linkORCID`, `maximoNivelEstudio`, `tituloPregrado`, `vinculacion`, `categoriaActualInvestigador` y `convocatoriaMinCiencias`; si falta alguno, o la cuenta no tiene documento, teléfono o fecha de nacimiento, responde `400`. Las respuestas de consulta siguen devolviendo `nombre`, `cc`, `cod`, `telefono` y `fechaNacimiento`, leídos de la cuenta. `tituloMaximoNivelEstudio` es opcional: puede omitirse o enviarse vacío; no bloquea la creación de la solicitud.

**Estados mínimos:** `Radicada`, `En revisión`, `Aprobada`, `Rechazada` y `Pendiente de información`. Las transiciones permitidas son `Radicada` → `En revisión` o `Pendiente de información`, `Pendiente de información` → `En revisión` y `En revisión` → `Aprobada` o `Rechazada`. Basta una sola decisión: la atiende el primer gestor (director o delegado) o `Admin` que la procese; si otro ya cambió el estado, la transición se rechaza con `400`. Sin permiso sobre la solicitud responde `403`. Las solicitudes antiguas sin semillero solo las gestiona `Admin`. Al aprobarse, el solicitante queda como integrante activo del semillero y, si su rol era `Visitante`, pasa a `Estudiante`; los demás roles se conservan. Si el solicitante es docente, `Admin` le asigna el rol `Docente` manualmente con `PUT /users/{userId}/roles`. La pantalla administrativa puede actualizarse mediante consulta periódica; si se requiere actualización push, se puede añadir SSE/WebSocket sin cambiar el modelo de solicitudes.

### Módulo 4. Actividades, proyectos y propuestas de investigación

**Objetivo:** registrar el trabajo de los semilleros y consultar el estado y avance de las investigaciones.

#### Actividades

| Método | Endpoint | Descripción | Prioridad / acceso | Historias |
|---|---|---|---|---|
| `GET` | `/seedbeds/{seedbedId}/activities` | Lista actividades; permite filtrar por periodo y estado (próxima, en curso o finalizada). | Must / Visitante según visibilidad; detalle privado restringido | HU-SEM-02, HU-SEM-04 |
| `POST` | `/seedbeds/{seedbedId}/activities` | Registra actividad con responsables y evidencias opcionales. | Must / Director, delegado o Admin | HU-SEM-04 |
| `GET` | `/activities/{id}` | Consulta el detalle de una actividad. | Must / Visitante según visibilidad | HU-SEM-04 |
| `PATCH` | `/activities/{id}` | Modifica datos, estado o responsables de una actividad. | Must / Director, delegado o Admin | HU-SEM-04 |

#### Proyectos y avance

| Método | Endpoint | Descripción | Prioridad / acceso | Historias |
|---|---|---|---|---|
| `GET` | `/projects` | Lista proyectos filtrables por semillero, estado y periodo. | Must / Visitante según visibilidad; vista completa para el rol autorizado | HU-SEM-02, HU-SEM-05 |
| `POST` | `/projects` | Registra proyecto con título, resumen, línea, responsables, integrantes, fechas, estado y avance entre 0 y 100. | Must / Docente responsable o Admin | HU-SEM-05 |
| `GET` | `/projects/{id}` | Consulta el proyecto y su avance según permisos. | Must / Visitante según visibilidad | HU-SEM-02, HU-SEM-07 |
| `PATCH` | `/projects/{id}` | Actualiza datos del proyecto y registra autor y fecha del cambio. Acepta `updatedAt` opcional (el valor leído en `GET`); si el proyecto cambió desde entonces responde `409` sin modificarlo. | Must / Docente responsable o Admin | HU-SEM-05 |
| `PATCH` | `/projects/{id}/progress` | Actualiza el porcentaje de avance; valida rango 0–100 y autorización del responsable. | Must / Docente responsable o Admin | HU-SEM-05, HU-SEM-07 |
| `GET` | `/projects/progress` | Resume avance por proyecto, semillero o periodo. | Must / Estudiante, Docente o Admin autorizado | HU-SEM-07 |
| `GET` | `/projects/{id}/history` | Consulta actualizaciones relevantes del proyecto. | Must / Estudiante, Docente o Admin autorizado | HU-SEM-05 |

**Visibilidad del avance:** en `GET /projects` y `GET /projects/{id}`, el campo `progress` se omite para Visitante y consultas sin sesión. Una sesión válida de Estudiante, Docente (incluido el alias profesor) o Admin recibe el porcentaje real en ambos endpoints y puede consultar `GET /projects/progress`, sin exigir pertenencia o responsabilidad en el proyecto. Las credenciales inválidas o expiradas devuelven `401`. Esta regla solo cambia la lectura: actualizar avance conserva los permisos de Docente responsable o Admin.

**Estados permitidos de proyecto:** únicamente `Activo` y `Finalizado`. Los proyectos nuevos y los convertidos desde propuestas aprobadas se crean en `Activo`; `Radicado` ya no es un estado válido y se rechaza con `400`. Los proyectos existentes en `Radicado` se migran a `Activo`, conservando su avance y demás datos, y se registra el cambio de estado en su historial.

**Personas del proyecto:** toda respuesta de proyecto incluye, además de `responsibleIds` y `memberIds`, las listas `responsibles` y `members` con `{"id":"<user-id>","name":"<nombre completo>"}` de cada id que corresponde a una cuenta existente, ordenadas por nombre (lista vacía `[]` si no hay). El nombre se muestra aunque el perfil esté oculto del directorio público; no se exponen otros datos personales.

**Proyectos del grupo sin semillero:** los proyectos del grupo importados del SGI UPTC y de GrupLAC no pertenecen a un semillero; en las respuestas de proyectos llegan con `seedbedId` vacío (`""`), no aparecen al filtrar por semillero y solo `Admin` puede modificarlos o actualizar su avance (`403` para el resto). `POST /projects` sigue exigiendo semillero.

#### Propuestas (fase posterior)

| Método | Endpoint | Descripción | Prioridad / acceso | Historias |
|---|---|---|---|---|
| `GET` | `/research-proposals` | Lista propuestas y sus estados de revisión. | Should / Estudiante, Docente o Admin autorizado | HU-SEM-06 |
| `POST` | `/research-proposals` | Registra título, problema, objetivos, metodología, responsables y anexos opcionales. | Should / Estudiante o Docente autorizado | HU-SEM-06 |
| `GET` | `/research-proposals/{id}` | Consulta propuesta, observaciones e historial. | Should / Estudiante, Docente o Admin autorizado | HU-SEM-06 |
| `PATCH` | `/research-proposals/{id}` | Actualiza propuesta u observaciones de revisión conforme a permisos. | Should / Estudiante, Docente o Admin autorizado | HU-SEM-06 |
| `POST` | `/research-proposals/{id}/convert-to-project` | Convierte una propuesta aprobada en proyecto activo conservando su historial. | Should / Docente o Admin autorizado | HU-SEM-06 |

#### Reseñas de semillero (mejora deseable)

| Método | Endpoint | Descripción | Prioridad / acceso | Historias |
|---|---|---|---|---|
| `POST` | `/seedbeds/{seedbedId}/reviews` | Envía reseña con autor, fecha y semillero asociado; genera notificación interna a `Admin`. | Could / Estudiante, Docente o Admin | HU-SEM-08 |
| `GET` | `/seedbeds/{seedbedId}/reviews` | Lista las reseñas publicadas del semillero con nombre del autor, texto y fecha; `404` si el semillero no existe o no es público. | Could / Público | HU-SEM-08 |
| `GET` | `/admin/seedbed-reviews` | Lista reseñas pendientes de moderación. | Could / Admin | HU-SEM-08 |
| `PATCH` | `/admin/seedbed-reviews/{id}/moderation` | Publica, oculta o rechaza una reseña y registra la decisión. | Could / Admin | HU-SEM-08 |

### Módulo 5. Integrantes y perfiles

**Objetivo:** mantener el directorio institucional y exponer solo la información pública de cada perfil.

| Método | Endpoint | Descripción | Prioridad / acceso | Historias |
|---|---|---|---|---|
| `GET` | `/members` | Busca y filtra integrantes por tipo, semillero o área; excluye perfiles inactivos de la vista pública. | Must / Visitante | HU-INT-02 |
| `POST` | `/members` | Crea perfil de `Estudiante` o `Docente` y valida campos obligatorios; acepta `institutional_email` opcional (`@uptc.edu.co`). `409` si el correo, el correo institucional (sin distinguir mayúsculas), el documento o el código estudiantil ya pertenecen a otra cuenta. | Must / Admin | HU-INT-01 |
| `GET` | `/members/{id}` | Consulta el perfil público o, con permiso, los campos internos (incluido `institutional_email` para Admin o el propio integrante). | Must / Visitante o rol autorizado | HU-INT-02 |
| `PATCH` | `/members/{id}` | Edita datos, `institutional_email` (omitido no cambia, `""` limpia, otro valor debe ser `@uptc.edu.co`), asociación a semilleros, visibilidad y enlaces CvLAC y Google Scholar. `cvlac` y `google_scholar` omitidos no cambian el enlace; `""` lo quita; otro valor debe ser URL http(s). `409` si el correo, el correo institucional, el documento o el código ya pertenecen a otra cuenta. | Must / Admin | HU-INT-01, HU-INT-03 |
| `PATCH` | `/members/{id}/status` | Activa o desactiva perfil sin borrar historial relacionado. | Must / Admin | HU-INT-01 |
| `GET` | `/members/{id}/publications` | Consulta artículos y publicaciones asociados al perfil cuando existan. | Must / Visitante según visibilidad | HU-INT-02 |

**Foto en perfiles de integrantes:** `GET /members` y `GET /members/{id}` incluyen `photo_url` en cada perfil: el enlace guardado con `PUT /users/me/photo` (cadena vacía si no hay). Es un dato público del perfil y se muestra también en el directorio.

**Enlaces académicos en perfiles de integrantes:** las respuestas de perfil (`GET /members`, `GET /members/{id}`, `PATCH /members/{id}` y `PATCH /users/me`) incluyen `orcid`, `cvlac` y `google_scholar` cuando tienen valor (`omitempty`). En `PATCH /members/{id}`, `google_scholar` sigue la misma regla tri-estado que `cvlac`.

### Módulo 6. Eventos, talleres y convocatorias

**Objetivo:** administrar eventos y ofrecer una agenda pública filtrable.

| Método | Endpoint | Descripción | Prioridad / acceso | Historias |
|---|---|---|---|---|
| `GET` | `/events` | Lista eventos en formato de agenda; permite filtros por tipo, fecha y estado, diferencia vencidos de próximos y, para `Admin` autenticado, incluye borradores, publicados, cancelados y ocultos. | Must / Visitante o Admin autorizado | HU-EVT-03 |
| `POST` | `/events` | Crea evento en borrador con fecha, hora, organizador, lugar/enlace e imagen opcional, y `seedbedId` opcional del semillero dueño (fijo después de creado). | Must / Docente o Admin; con `seedbedId`, director o delegado de ese semillero (o `Admin`) | HU-EVT-01 |
| `GET` | `/events/{id}` | Consulta detalle e información de inscripción, si existe. | Must / Visitante si está publicado | HU-EVT-03 |
| `PATCH` | `/events/{id}` | Actualiza los datos del evento y registra fecha de modificación. Acepta `updatedAt` opcional (el valor leído en `GET`); si el evento cambió desde entonces responde `409` sin modificarlo. | Must / Docente organizador, director o delegado del semillero del evento, o Admin | HU-EVT-02 |
| `POST` | `/events/{id}/publish` | Publica un evento en borrador u oculto. | Must / Docente organizador, director o delegado del semillero del evento, o Admin | HU-EVT-01, HU-EVT-02 |
| `POST` | `/events/{id}/cancel` | Cancela el evento conservando su información histórica. | Must / Docente organizador, director o delegado del semillero del evento, o Admin | HU-EVT-02 |
| `POST` | `/events/{id}/hide` | Oculta el evento sin borrarlo. | Must / Docente organizador, director o delegado del semillero del evento, o Admin | HU-EVT-02 |

### Módulo 7. Información institucional

**Objetivo:** gestionar páginas institucionales editables sin cambios de código.

| Método | Endpoint | Descripción | Prioridad / acceso | Historias |
|---|---|---|---|---|
| `GET` | `/content/pages` | Lista secciones institucionales publicadas (historia, objetivos, misión, visión y áreas). | Must / Visitante | HU-INFO-01 |
| `GET` | `/content/pages/{slug}` | Consulta una página publicada por identificador legible. | Must / Visitante | HU-INFO-01 |
| `GET` | `/admin/content/pages` | Lista borradores y páginas publicadas. | Must / Admin | HU-INFO-02 |
| `POST` | `/admin/content/pages` | Crea página en borrador y registra autor. | Must / Admin | HU-INFO-02 |
| `PATCH` | `/admin/content/pages/{id}` | Edita título y contenido; sanitiza formato permitido y registra actualización. | Must / Admin | HU-INFO-02 |
| `POST` | `/admin/content/pages/{id}/publish` | Publica la versión vigente de una página. | Must / Admin | HU-INFO-02 |

**Formato de páginas institucionales:** las listas responden `{pages: [...]}`. Cada página contiene `id`, `slug`, `title`, `content`, `status` (`borrador` o `publicado`), `authorId`, `authorName`, `createdAt`, `updatedAt` y `publishedAt` opcional. Crear/editar recibe `{slug, title, content}`; el slug usa minúsculas, números y guiones entre palabras. Crear devuelve `201` en borrador; editar y publicar devuelven `200` con la página. Editar conserva el estado, de modo que guardar una página publicada actualiza su contenido público inmediatamente; no existe acción de despublicación. El servidor sanitiza HTML permitido. Errores `{error}`: `400` datos o transición de publicación inválidos, `401` sin sesión, `403` sin permiso Admin, `404` página inexistente y `409` slug duplicado.

### Módulo 8. Tablero de comunicados y lectura

**Objetivo:** publicar directrices con adjuntos y ofrecer trazabilidad de lectura por `Docente`.

| Método | Endpoint | Descripción | Prioridad / acceso | Historias |
|---|---|---|---|---|
| `GET` | `/announcements` | Lista comunicados publicados y, para el autor o un Admin, también los borradores visibles; indica si el usuario autenticado ya confirmó lectura. | Must / Docente o Admin autorizado | HU-COM-02 |
| `POST` | `/announcements` | Crea comunicado con título, descripción y referencias a archivos adjuntos permitidos. | Must / Docente o Admin autorizado | HU-COM-01 |
| `GET` | `/announcements/{id}` | Consulta comunicado y descarga autorizada de sus adjuntos. | Must / Docente o Admin autorizado | HU-COM-01, HU-COM-02 |
| `PATCH` | `/announcements/{id}` | Edita comunicado conforme a permisos y estado de publicación. | Must / Docente o Admin autorizado | HU-COM-01 |
| `POST` | `/announcements/{id}/publish` | Publica el comunicado para sus destinatarios. | Must / Docente o Admin autorizado | HU-COM-01 |
| `POST` | `/announcements/{id}/read-confirmations` | Confirma lectura de forma idempotente y registra fecha y hora. | Must / Docente o Admin autorizado | HU-COM-02 |
| `GET` | `/announcements/{id}/read-status` | Muestra al autor el estado Leído/Pendiente por docente. | Must / Docente o Admin autorizado | HU-COM-01 |

### Módulo 9. Cronograma interno

**Objetivo:** consultar y agendar reuniones, tutorías e hitos internos según semillero y participantes.

| Método | Endpoint | Descripción | Prioridad / acceso | Historias |
|---|---|---|---|---|
| `GET` | `/internal-calendar/events` | Consulta eventos internos por rango de fechas, vista semanal/mensual y semillero. Los estudiantes solo ven los de su semillero. | Must / Estudiante, Docente o Admin | HU-CRO-01 |
| `POST` | `/internal-calendar/events` | Crea reunión o hito con título, fechas, horas y participantes. | Must / Director o delegado del semillero, o Admin | HU-CRO-01 |
| `GET` | `/internal-calendar/events/{id}` | Consulta detalle y participantes según permisos. | Must / Estudiante, Docente o Admin autorizado | HU-CRO-01 |
| `PATCH` | `/internal-calendar/events/{id}` | Actualiza evento interno o participantes. | Must / Director o delegado del semillero, o Admin | HU-CRO-01 |
| `DELETE` | `/internal-calendar/events/{id}` | Cancela/elimina lógicamente un evento interno conservando trazabilidad. | Must / Director o delegado del semillero, o Admin | HU-CRO-01 |

### Módulo 10. Enlaces oficiales

**Objetivo:** centralizar enlaces externos por categoría y mantener su vigencia sin perder historial.

| Método | Endpoint | Descripción | Prioridad / acceso | Historias |
|---|---|---|---|---|
| `GET` | `/links` | Visitante y usuarios no administradores: lista enlaces activos y visibles; Admin activo: lista enlaces en cualquier estado. Filtra por categoría y orden. | Must / Visitante o Admin | HU-LIN-01, HU-LIN-02 |
| `POST` | `/links` | Crea enlace y valida esquema/formato de URL. | Must / Admin | HU-LIN-02 |
| `PATCH` | `/links/{id}` | Actualiza nombre, descripción, destino, categoría, visibilidad u orden; registra autor y fecha. | Must / Admin | HU-LIN-02 |
| `PATCH` | `/links/{id}/status` | Activa, desactiva u oculta un enlace sin borrar historial. | Must / Admin | HU-LIN-01, HU-LIN-02 |

**Formato de enlaces oficiales:** `GET /links` responde `{links: [...]}`. Cada enlace incluye `id`, `name`, `description`, `url`, `category`, `visible`, `order`, `status`, `updatedBy`, `updatedAt` y `createdAt`. Crear/editar recibe `{name, description, url, category, visible, order}`; nombre y descripción no vacíos, URL absoluta HTTP/HTTPS, orden entero no negativo y categoría `redes-sociales`, `cvlac`, `gruplac`, `minciencias` o `repositorios`. Crear responde `201` con estado `activo`; editar responde `200` y conserva el estado. Cambiar estado recibe `{status: "activo|inactivo|oculto"}` y devuelve `200`; activar marca `visible=true` y desactivar/ocultar marca `visible=false`. La vista pública muestra solo activos y visibles con URL válida; el administrador recibe todos y aplica ese mismo filtro para la vista previa pública. Errores `{error}`: `400` datos/categoría/estado inválidos, `401` sin sesión, `403` sin permiso Admin y `404` enlace inexistente.

### Módulo 11. Roles, permisos y paneles

**Objetivo:** aplicar autorización en backend y entregar al frontend el contexto necesario para adaptar el panel.

| Método | Endpoint | Descripción | Prioridad / acceso | Historias |
|---|---|---|---|---|
| `GET` | `/roles` | Consulta el catálogo fijo de roles: `Visitante`, `Estudiante`, `Docente` y `Admin`. | Must / Admin | HU-TR-01 |
| `GET` | `/permissions` | Consulta permisos disponibles para administrar los cuatro roles del sistema. | Must / Admin | HU-TR-01 |
| `GET` | `/roles/{roleId}/permissions` | Consulta los permisos asociados a un rol existente. | Must / Admin | HU-TR-01 |
| `PUT` | `/roles/{roleId}/permissions` | Asigna o retira permisos del rol; no permite crear roles fuera del catálogo ni autoasignarse privilegios. | Must / Admin | HU-TR-01 |
| `GET` | `/users/{userId}/roles` | Consulta roles asignados a un usuario. | Must / Admin | HU-TR-01 |
| `PUT` | `/users/{userId}/roles` | Reemplaza o asigna uno de los cuatro roles con validación de permisos y prevención de autoasignación. | Must / Admin | HU-AUTH-01, HU-TR-01 |
| `GET` | `/admin/members` | Lista todas las cuentas al omitir `q`; permite filtrar opcionalmente por nombre, correo de acceso o correo institucional mediante `q` e incluye inactivas, `firebase_uid`, `email`, `institutional_email`, documento, rol y estado. Mantiene la respuesta `{"users": [...]}`. Solo vista administrativa. | Must / Admin | HU-AUTH-01, HU-TR-01 |
| `GET` | `/users/me/dashboard` | Devuelve resumen de tareas y accesos permitidos según rol y contexto. | Must / Estudiante, Docente o Admin | HU-TR-02 |

**Regla:** todos los endpoints de escritura deben comprobar el permiso requerido y el contexto (por ejemplo, pertenencia al semillero). La interfaz solo consume los permisos; no los concede.

### Módulo 12. Auditoría

**Objetivo:** conservar una bitácora inmutable de acciones críticas y permitir su consulta autorizada.

| Método | Endpoint | Descripción | Prioridad / acceso | Historias |
|---|---|---|---|---|
| `GET` | `/audit-logs` | Consulta bitácora filtrable por actor, acción, entidad y periodo. | Must / Admin con permiso de auditoría | HU-TR-03 |

La bitácora se genera internamente al modificar roles, solicitudes, semilleros, proyectos, eventos, comunicados y contenidos. Registra actor, acción, entidad, fecha, resultado y origen disponible. No se expone endpoint de edición o eliminación para usuarios operativos.

### Módulo 13. Archivos adjuntos (servicio transversal)

**Objetivo:** reutilizar una forma segura de cargar y consultar archivos de comunicados, evidencias, propuestas y eventos.

| Método | Endpoint | Descripción | Prioridad / acceso | Historias |
|---|---|---|---|---|
| `POST` | `/files` | Sube un archivo, valida tamaño y tipo permitido y devuelve un identificador para asociarlo a una entidad. | Must / Estudiante, Docente o Admin según contexto | HU-COM-01, HU-SEM-04, HU-SEM-06, HU-EVT-01 |
| `GET` | `/files/{id}` | Descarga o consulta metadatos del archivo tras validar permisos de acceso a la entidad asociada. | Must / Rol autorizado según contexto | HU-COM-01, HU-SEM-04, HU-SEM-06, HU-EVT-01 |

Para comunicados se permiten PDF, Word y Excel, según la historia de usuario. Los archivos privados no deben quedar disponibles mediante URL pública predecible.

**Formato del servicio de archivos:** `POST /files` recibe `multipart/form-data` con `file` (binario), `entityType` (`announcement`, `event`, `activity`, `project`, `proposal` o `evidence`) y `entityId` (UUID de una entidad existente). Requiere sesión activa y acceso autorizado a esa entidad; máximo 10 MiB por archivo. Responde `201` con `{id, entityType, entityId, name, contentType, size, uploadedBy, createdAt}`. En comunicados se usan PDF, DOC, DOCX, XLS y XLSX. El servicio también admite JPEG/PNG para los demás contextos admitidos; el backend valida extensión y contenido. `GET /files/{id}` devuelve el binario con `Content-Type` y `Content-Disposition: attachment`, usando la sesión y los permisos del archivo/entidad. Errores en JSON `{error}`: `400` para archivo o multipart inválido, `401` sin sesión, `403` para carga no autorizada, `404` para descarga inexistente o no accesible y `500` ante fallo interno.

**Adjuntos cargados de comunicados:** crear primero el borrador con `POST /announcements` cuando aún no tenga id; subir con `entityType=announcement` y el id del borrador; asociar cada resultado mediante `PATCH /announcements/{id}` en `attachments: [{name, url}]`, donde `url` es la URL absoluta de `/files/{id}` en la base de API configurada. La descarga de esos adjuntos se realiza por `GET /files/{id}` con credenciales, conservando los enlaces externos anteriores. El borrador se publica mediante su acción independiente, una vez guardados los adjuntos.


## 4. Requisitos transversales y fuera del catálogo de endpoints

- **Seguridad (HU-NF-04):** HTTPS en despliegues; validación y sanitización en backend; control de sesión; mínimos privilegios; datos personales filtrados por autorización. Aplican a todos los módulos.
- **Auditoría:** registrar operaciones críticas de manera uniforme, sin permitir alteración desde la API operativa.
- **Interfaz e identidad visual (HU-NF-01, HU-NF-02, HU-NF-03):** identidad institucional, accesibilidad, diseño responsive, estados de carga/éxito/error y consistencia visual son responsabilidades de frontend/diseño; no requieren endpoints específicos. La API debe entregar errores de validación claros y consistentes.
- **Notificaciones:** avisos de revisión de reseñas y otros eventos pueden generarse internamente. La primera versión no requiere una API pública de notificaciones salvo que se decida construir una bandeja de notificaciones.
- **Errores:** usar códigos HTTP coherentes y un formato común de error, sin revelar credenciales, existencia de cuentas ni datos no autorizados.

## 5. Orden sugerido de implementación

1. **Base de Must:** autenticación/sesión, semilleros, solicitudes de registro, roles/permisos, auditoría y archivos.
2. **Operación académica Must:** membresías, integrantes/perfiles, actividades/proyectos, eventos, comunicados, cronograma, contenidos institucionales y enlaces, siempre relacionados con el `seedbedId` cuando aplique.
3. **Should:** recuperación de contraseña y propuestas de investigación.
4. **Could:** reseñas y moderación de semilleros.

El orden es una sugerencia de dependencias: permisos y auditoría deben estar disponibles desde el inicio para proteger los módulos administrativos.
