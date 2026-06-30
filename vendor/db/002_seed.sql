INSERT INTO employees (name, email, role, salary)
VALUES
    ('John Doe', 'john@example.com', 'Developer', 50000),
    ('Jane Smith', 'jane@example.com', 'Manager', 75000)
ON CONFLICT (email) DO NOTHING;


-- ── GOODS ─────────────────────────────────────────────────────────────────────
INSERT INTO categories (id, name, code, level, segment, description)
VALUES
    (
        '10000000-0000-0000-0000-000000000001',
        'Goods',
        'GOODS',
        'L1',
        'GOODS',
        'Physical product procurement'
    )
ON CONFLICT (code) DO NOTHING;

INSERT INTO categories (id, parent_id, name, code, level, segment)
VALUES
    (
        '10000000-0000-0000-0000-000000000010',
        '10000000-0000-0000-0000-000000000001',
        'Raw Materials',
        'GOODS-RAW',
        'L2',
        'GOODS'
    ),
    (
        '10000000-0000-0000-0000-000000000011',
        '10000000-0000-0000-0000-000000000001',
        'Packaging Materials',
        'GOODS-PKG',
        'L2',
        'GOODS'
    )
ON CONFLICT (code) DO NOTHING;

INSERT INTO categories (id, parent_id, name, code, level, segment)
VALUES
    (
        '10000000-0000-0000-0000-000000000101',
        '10000000-0000-0000-0000-000000000010',
        'Steel & Metal',
        'GOODS-RAW-STEEL',
        'L3',
        'GOODS'
    ),
    (
        '10000000-0000-0000-0000-000000000102',
        '10000000-0000-0000-0000-000000000010',
        'Plastics & Polymers',
        'GOODS-RAW-PLAST',
        'L3',
        'GOODS'
    )
ON CONFLICT (code) DO NOTHING;

-- ── INFORMATION TECHNOLOGY ────────────────────────────────────────────────────
INSERT INTO categories (id, name, code, level, segment, description)
VALUES
    (
        '20000000-0000-0000-0000-000000000001',
        'Information Technology',
        'IT',
        'L1',
        'IT',
        'IT hardware, software, and cloud services'
    )
ON CONFLICT (code) DO NOTHING;

INSERT INTO categories (id, parent_id, name, code, level, segment)
VALUES
    (
        '20000000-0000-0000-0000-000000000010',
        '20000000-0000-0000-0000-000000000001',
        'IT Hardware Buy',
        'IT-HW-BUY',
        'L2',
        'IT'
    )
ON CONFLICT (code) DO NOTHING;

INSERT INTO categories (id, parent_id, name, code, level, segment)
VALUES
    (
        '20000000-0000-0000-0000-000000000101',
        '20000000-0000-0000-0000-000000000010',
        'Laptops & Desktops',
        'IT-HW-BUY-LAPTOP',
        'L3',
        'IT'
    ),
    (
        '20000000-0000-0000-0000-000000000102',
        '20000000-0000-0000-0000-000000000010',
        'Servers & Storage',
        'IT-HW-BUY-SERVER',
        'L3',
        'IT'
    )
ON CONFLICT (code) DO NOTHING;