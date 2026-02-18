-- +goose Up
-- +goose StatementBegin

-- Root level (depth=0, is_leaf=false)
INSERT INTO accounts (code, name, type, normal_balance, parent_id, depth, is_leaf) VALUES
('1', 'Aset', 'asset', 'debit', NULL, 0, false),
('2', 'Liabilitas', 'liability', 'credit', NULL, 0, false),
('3', 'Ekuitas', 'equity', 'credit', NULL, 0, false),
('7', 'Pendapatan', 'revenue', 'credit', NULL, 0, false),
('8', 'Beban', 'expense', 'debit', NULL, 0, false),
('9', 'Lain-lain', 'expense', 'debit', NULL, 0, false);

-- Level 1 groups (depth=1, is_leaf=false)
INSERT INTO accounts (code, name, type, normal_balance, parent_id, depth, is_leaf) VALUES
('10', 'Aset Lancar', 'asset', 'debit', (SELECT id FROM accounts WHERE code='1'), 1, false),
('11', 'Aset Tidak Lancar', 'asset', 'debit', (SELECT id FROM accounts WHERE code='1'), 1, false),
('20', 'Liabilitas Jangka Pendek', 'liability', 'credit', (SELECT id FROM accounts WHERE code='2'), 1, false),
('30', 'Ekuitas', 'equity', 'credit', (SELECT id FROM accounts WHERE code='3'), 1, false),
('70', 'Pendapatan TopUp IFORTE', 'revenue', 'credit', (SELECT id FROM accounts WHERE code='7'), 1, false),
('71', 'Pendapatan Lain', 'revenue', 'credit', (SELECT id FROM accounts WHERE code='7'), 1, false),
('80', 'Beban Administrasi', 'expense', 'debit', (SELECT id FROM accounts WHERE code='8'), 1, false),
('81', 'Beban Operasional', 'expense', 'debit', (SELECT id FROM accounts WHERE code='8'), 1, false),
('82', 'Beban Pemasaran', 'expense', 'debit', (SELECT id FROM accounts WHERE code='8'), 1, false),
('90', 'Pendapatan/Beban Non-Operasional', 'expense', 'debit', (SELECT id FROM accounts WHERE code='9'), 1, false);

-- Level 2 sub-groups and leaf accounts (depth=2)
INSERT INTO accounts (code, name, type, normal_balance, parent_id, depth, is_leaf) VALUES
-- Aset Lancar
('101', 'Kas', 'asset', 'debit', (SELECT id FROM accounts WHERE code='10'), 2, true),
('102', 'Bank BCA', 'asset', 'debit', (SELECT id FROM accounts WHERE code='10'), 2, true),
('103', 'Bank Mandiri', 'asset', 'debit', (SELECT id FROM accounts WHERE code='10'), 2, true),
('104', 'Bank BNI', 'asset', 'debit', (SELECT id FROM accounts WHERE code='10'), 2, true),
('105', 'Bank BRI', 'asset', 'debit', (SELECT id FROM accounts WHERE code='10'), 2, true),
('106', 'Piutang Usaha', 'asset', 'debit', (SELECT id FROM accounts WHERE code='10'), 2, true),
('107', 'Uang Muka', 'asset', 'debit', (SELECT id FROM accounts WHERE code='10'), 2, true),
-- Aset Tidak Lancar
('111', 'Peralatan', 'asset', 'debit', (SELECT id FROM accounts WHERE code='11'), 2, true),
('112', 'Akumulasi Penyusutan', 'asset', 'debit', (SELECT id FROM accounts WHERE code='11'), 2, true),
-- Liabilitas
('201', 'Utang Usaha', 'liability', 'credit', (SELECT id FROM accounts WHERE code='20'), 2, true),
('202', 'Utang Pajak (PPN)', 'liability', 'credit', (SELECT id FROM accounts WHERE code='20'), 2, true),
('203', 'Utang Gaji', 'liability', 'credit', (SELECT id FROM accounts WHERE code='20'), 2, true),
-- Ekuitas
('301', 'Modal Disetor', 'equity', 'credit', (SELECT id FROM accounts WHERE code='30'), 2, true),
('302', 'Laba Ditahan', 'equity', 'credit', (SELECT id FROM accounts WHERE code='30'), 2, true),
-- Pendapatan TopUp IFORTE sub-group
('701', 'Pendapatan IFORTE', 'revenue', 'credit', (SELECT id FROM accounts WHERE code='70'), 2, false),
('702', 'Pendapatan Jasa', 'revenue', 'credit', (SELECT id FROM accounts WHERE code='70'), 2, true),
('703', 'Refund', 'revenue', 'credit', (SELECT id FROM accounts WHERE code='70'), 2, true),
-- Pendapatan Lain
('710', 'Pendapatan Manual', 'revenue', 'credit', (SELECT id FROM accounts WHERE code='71'), 2, true),
('719', 'Pendapatan TopUp Lain', 'revenue', 'credit', (SELECT id FROM accounts WHERE code='71'), 2, true),
-- Beban Administrasi
('801', 'Gaji Direksi', 'expense', 'debit', (SELECT id FROM accounts WHERE code='80'), 2, true),
('802', 'Gaji Karyawan', 'expense', 'debit', (SELECT id FROM accounts WHERE code='80'), 2, true),
('803', 'Freelance', 'expense', 'debit', (SELECT id FROM accounts WHERE code='80'), 2, true),
('804', 'Komisi', 'expense', 'debit', (SELECT id FROM accounts WHERE code='80'), 2, true),
-- Beban Operasional
('811', 'Server', 'expense', 'debit', (SELECT id FROM accounts WHERE code='81'), 2, true),
('812', 'Google Workspace', 'expense', 'debit', (SELECT id FROM accounts WHERE code='81'), 2, true),
('813', 'Cloudflare', 'expense', 'debit', (SELECT id FROM accounts WHERE code='81'), 2, true),
('814', 'Moqups', 'expense', 'debit', (SELECT id FROM accounts WHERE code='81'), 2, true),
('815', 'Domain', 'expense', 'debit', (SELECT id FROM accounts WHERE code='81'), 2, true),
('816', 'Perjalanan Dinas', 'expense', 'debit', (SELECT id FROM accounts WHERE code='81'), 2, true),
('817', 'Pelatihan', 'expense', 'debit', (SELECT id FROM accounts WHERE code='81'), 2, true),
('818', 'Langganan Tools', 'expense', 'debit', (SELECT id FROM accounts WHERE code='81'), 2, true),
('819', 'Credit AI', 'expense', 'debit', (SELECT id FROM accounts WHERE code='81'), 2, true),
-- Beban Pemasaran
('821', 'Jasa Manage Iklan', 'expense', 'debit', (SELECT id FROM accounts WHERE code='82'), 2, true),
('822', 'Iklan Facebook', 'expense', 'debit', (SELECT id FROM accounts WHERE code='82'), 2, true),
('823', 'Iklan Google', 'expense', 'debit', (SELECT id FROM accounts WHERE code='82'), 2, true),
('824', 'Iklan TikTok', 'expense', 'debit', (SELECT id FROM accounts WHERE code='82'), 2, true),
('825', 'Iklan Lain-lain', 'expense', 'debit', (SELECT id FROM accounts WHERE code='82'), 2, true),
-- Lain-lain
('901', 'Pendapatan Lain', 'expense', 'debit', (SELECT id FROM accounts WHERE code='90'), 2, true),
('902', 'Biaya Lain', 'expense', 'debit', (SELECT id FROM accounts WHERE code='90'), 2, true),
('903', 'Admin Bank', 'expense', 'debit', (SELECT id FROM accounts WHERE code='90'), 2, true),
('904', 'Bunga Bank', 'expense', 'debit', (SELECT id FROM accounts WHERE code='90'), 2, true),
('905', 'Pajak Bunga', 'expense', 'debit', (SELECT id FROM accounts WHERE code='90'), 2, true);

-- Level 3 leaf accounts under 701 Pendapatan IFORTE
INSERT INTO accounts (code, name, type, normal_balance, parent_id, depth, is_leaf) VALUES
('7011', 'Pendapatan MCP', 'revenue', 'credit', (SELECT id FROM accounts WHERE code='701'), 3, true),
('7019', 'Pendapatan IFORTE Lain', 'revenue', 'credit', (SELECT id FROM accounts WHERE code='701'), 3, true);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM accounts;
-- +goose StatementEnd
