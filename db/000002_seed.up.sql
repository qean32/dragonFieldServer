-- categories
INSERT INTO public.categories (id, name) VALUES
    (1, 'Персонаж'),
    (2, 'Вид'),
    (3, 'Предмет'),
    (4, 'Карта'),
    (5, 'Механика')
ON CONFLICT (id) DO NOTHING;

-- sub_categories
INSERT INTO public.sub_categories (id, name, category_id) VALUES
    (1,  'Игровой персонаж',     1),
    (2,  'NPC',                  1),
    (3,  'Монстр',               1),
    (4,  'Класс',                1),
    (5,  'Раса',                 1),
    (6,  'Предыстория',          1),
    (7,  'Архетип',              1),

    (8,  'Ландшафт',             2),
    (9,  'Интерьер',             2),
    (10, 'Портрет',              2),
    (11, 'Существо',             2),
    (12, 'Символика',            2),
    (13, 'Артефакт',             2),

    (14, 'Оружие',               3),
    (15, 'Броня',                3),
    (16, 'Расходник',            3),
    (17, 'Материал',             3),
    (18, 'Инструмент',           3),
    (19, 'Сокровище',            3),
    (20, 'Квестовый предмет',    3),

    (21, 'Регион',               4),
    (22, 'Город',                4),
    (23, 'Подземелье',           4),
    (24, 'Здание',               4),
    (25, 'Битва',                4),
    (26, 'Мир',                  4),

    (27, 'Правило',              5),
    (28, 'Заклинание',           5),
    (29, 'Способность',          5),
    (30, 'Состояние',            5),
    (31, 'Снаряжение',           5),
    (32, 'Экономика',            5)
ON CONFLICT (id) DO NOTHING;

-- tags
INSERT INTO public.tags (id, name) VALUES
    (1,  'common'),
    (2,  'uncommon'),
    (3,  'rare'),
    (4,  'epic'),
    (5,  'legendary'),

    (6,  'homebrew'),
    (7,  'official'),
    (8,  'wip'),
    (9,  'playtest'),

    (10, 'npc'),
    (11, 'boss'),
    (12, 'player-facing'),
    (13, 'gm-only'),

    (14, 'dark'),
    (15, 'humor'),
    (16, 'grimdark'),
    (17, 'high-fantasy'),
    (18, 'low-fantasy'),
    (19, 'sci-fi'),
    (20, 'horror'),

    (21, 'dnd5e'),
    (22, 'pathfinder'),
    (23, 'osr'),
    (24, 'system-agnostic'),

    (25, 'tradeable'),
    (26, 'quest'),
    (27, 'crafting'),
    (28, 'lore')
ON CONFLICT (id) DO NOTHING;

-- Синхронизируем sequence, чтобы будущие INSERT без id не конфликтовали.
SELECT setval(pg_get_serial_sequence('public.categories',     'id'), (SELECT MAX(id) FROM public.categories),     true);
SELECT setval(pg_get_serial_sequence('public.sub_categories', 'id'), (SELECT MAX(id) FROM public.sub_categories), true);
SELECT setval(pg_get_serial_sequence('public.tags',           'id'), (SELECT MAX(id) FROM public.tags),           true);
