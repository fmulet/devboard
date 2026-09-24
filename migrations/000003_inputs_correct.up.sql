BEGIN;

-- 1. Actualizar los datos viejos en la tabla para que usen guiones bajos
UPDATE tasks
SET status = 'in_progress'
WHERE status = 'in progress';

-- 2. Eliminar la restricción vieja que está bloqueando el 'in_progress'
ALTER TABLE tasks
DROP CONSTRAINT IF EXISTS tasks_status_check;

-- 3. Crear la nueva restricción que acepta el formato de tu Go domain
ALTER TABLE tasks
ADD CONSTRAINT tasks_status_check
CHECK (status IN ('todo', 'in_progress', 'done'));

COMMIT;
