# Requerimientos: Esquema de Credenciales de Usuario

## R1
EL SISTEMA DEBE almacenar el correo electrónico (`email`) y el hash de la contraseña (`password_hash`) asociados de manera estricta al identificador único de cada usuario.

## R2
EL SISTEMA DEBE asegurar que el correo electrónico almacenado sea único en toda la aplicación para evitar cuentas duplicadas.

## R3
EL SISTEMA DEBE incluir un script de migración SQL (`db/migrations/005_user_credentials.sql` o modificación directa de `001_initial_schema.sql` al estar en fase temprana) que aplique estos cambios de manera idempotente.

## R4
EL SISTEMA DEBE mapear estos nuevos campos en el modelo de dominio en Go (`internal/domain/models.go`) para permitir su lectura e inserción desde los repositorios.
