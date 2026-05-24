-- Users (password = "password123" semua, bcrypt hash)
INSERT INTO users (username, password, fullname, role) VALUES
('admin',   '$2a$10$275kfG3Eku/1.ZcRmDivC.7nxeLYa2Tv6Y3Q..5.67TJb0bcXStwS', 'Administrator',    'admin'),
('budi',    '$2a$10$275kfG3Eku/1.ZcRmDivC.7nxeLYa2Tv6Y3Q..5.67TJb0bcXStwS', 'Budi Santoso',     'user'),
('sari',    '$2a$10$275kfG3Eku/1.ZcRmDivC.7nxeLYa2Tv6Y3Q..5.67TJb0bcXStwS', 'Sari Dewi',        'user'),
('rizky',   '$2a$10$275kfG3Eku/1.ZcRmDivC.7nxeLYa2Tv6Y3Q..5.67TJb0bcXStwS', 'Rizky Pratama',    'user'),
('diana',   '$2a$10$275kfG3Eku/1.ZcRmDivC.7nxeLYa2Tv6Y3Q..5.67TJb0bcXStwS', 'Diana Putri',      'user');

-- Boards
INSERT INTO boards (name, description, created_by) VALUES
('Sprint 1 - Core Features',    'Development sprint pertama untuk fitur utama',     1),
('Sprint 2 - Dashboard',        'Pengembangan dashboard dan reporting',              1),
('Maintenance & Bug Fixes',     'Tracking bug dan perbaikan sistem',                2);

-- Board Members
INSERT INTO board_members (board_id, user_id, role) VALUES
-- Sprint 1
(1, 1, 'owner'),
(1, 2, 'member'),
(1, 3, 'member'),
(1, 4, 'member'),
-- Sprint 2
(2, 1, 'owner'),
(2, 3, 'member'),
(2, 5, 'member'),
-- Maintenance
(3, 2, 'owner'),
(3, 4, 'member'),
(3, 5, 'member');

-- Tasks Sprint 1 (board_id = 1)
INSERT INTO tasks (board_id, title, description, status, priority, assigned_to, due_date, created_by) VALUES
-- Critical / High priority (untuk test Attention Logic Dashboard)
(1, 'Setup database schema',        'Buat semua tabel dan index',               'done',        'critical', 2, '2026-05-10', 1),
(1, 'Implementasi auth middleware',  'Session-based auth dengan bcrypt',         'done',        'high',     3, '2026-05-12', 1),
(1, 'CRUD Board & Task API',        'Handler + repository untuk board dan task', 'in_progress', 'critical', 4, '2026-05-20', 1),
(1, 'Attention Logic Dashboard',    'Filter dan highlight task by urgency',      'in_progress', 'high',     2, '2026-05-22', 1),
(1, 'Unit testing handler',         'Test semua endpoint utama',                 'todo',        'normal',   3, '2026-05-25', 1),
(1, 'Dokumentasi API',              'Tulis dokumentasi route dan response',      'todo',        'low',      4, '2026-05-28', 1),

-- Tasks Sprint 2 (board_id = 2)
(2, 'Design dashboard UI',          'Wireframe dan mockup tampilan dashboard',   'done',        'high',     5, '2026-05-15', 1),
(2, 'Implementasi chart priority',  'Pie chart distribusi priority task',        'in_progress', 'critical', 3, '2026-05-24', 1),
(2, 'Export laporan PDF',           'Generate laporan bulanan ke PDF',           'todo',        'normal',   5, '2026-05-30', 1),
(2, 'Notifikasi task overdue',      'Alert task yang melewati due date',         'todo',        'high',     3, '2026-06-01', 1),

-- Tasks Maintenance (board_id = 3)
(3, 'Fix login redirect bug',       'User kadang tidak redirect setelah login',  'in_progress', 'critical', 4, '2026-05-24', 2),
(3, 'Fix template rendering',       'Halaman boards kadang tampil kosong',       'in_progress', 'critical', 5, '2026-05-24', 2),
(3, 'Optimasi query task list',     'Query lambat saat data > 1000 rows',        'todo',        'high',     2, '2026-05-26', 2),
(3, 'Update dependency pgx',        'Upgrade pgx ke versi terbaru',              'todo',        'low',      4, '2026-05-31', 2);

-- Task Logs (audit trail)
INSERT INTO task_logs (task_id, user_id, action, note) VALUES
(1, 1, 'created', 'Task dibuat'),
(1, 2, 'updated', 'Status diubah ke in_progress'),
(1, 2, 'updated', 'Status diubah ke done'),
(2, 1, 'created', 'Task dibuat'),
(2, 3, 'updated', 'Status diubah ke done'),
(3, 1, 'created', 'Task dibuat'),
(3, 4, 'updated', 'Mulai pengerjaan'),
(4, 1, 'created', 'Task dibuat'),
(4, 2, 'updated', 'Mulai implementasi filter'),
(11, 2, 'created', 'Bug dilaporkan oleh tim QA'),
(12, 2, 'created', 'Bug ditemukan saat testing');