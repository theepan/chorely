-- +goose Up

-- Demo children so a fresh install isn't empty. Remove them from the parent
-- "Kids" tab and add your own whenever you're ready.
insert into children (slug, name, initial, age, theme, opening_points) values
    ('sam',  'Sam',  'S', 9, 'teal',  0),
    ('alex', 'Alex', 'A', 7, 'coral', 0)
on conflict (slug) do nothing;

-- Catalog chores. Define once; schedule on any weekday.
insert into tasks (slug, title, emoji, points, sort) values
    ('bed',     'Make the bed',     '🛏️',  5,  0),
    ('teeth',   'Brush teeth',      '🪥',  5,  1),
    ('bag',     'Pack school bag',  '🎒',  5,  2),
    ('hw',      'Homework',         '📚', 15,  3),
    ('read',    'Read 20 minutes',  '📖', 10,  4),
    ('cat',     'Feed the cat',     '🐱', 10,  5),
    ('room',    'Tidy room',        '🧸', 10,  6),
    ('dishes',  'Help with dishes', '🍽️', 10,  7),
    ('piano',   'Practice piano',   '🎹', 15,  8),
    ('plants',  'Water the plants', '🪴',  5,  9),
    ('trash',   'Take out trash',   '🗑️', 10, 10),
    ('laundry', 'Laundry helper',   '🧺', 10, 11)
on conflict (slug) do nothing;

-- Rewards store. What kids can spend their points on.
insert into rewards (slug, title, emoji, cost, tag, sort) values
    ('tv30',     '30 min extra TV',     '📺',  40, 'screen', 0),
    ('late',     'Stay up 30 min late', '🌙',  50, 'time',   1),
    ('dinner',   'Pick tonight’s dinner', '🍕', 60, 'treat',  2),
    ('icecream', 'Ice-cream trip',      '🍦',  70, 'treat',  3),
    ('movie',    'Movie night pick',    '🎬',  80, 'screen', 4),
    ('friend',   'Friend hangout',      '👫', 100, 'social', 5),
    ('game',     '1 hr video games',    '🎮', 120, 'screen', 6),
    ('sleepover','Sleepover',           '🏠', 200, 'social', 7)
on conflict (slug) do nothing;

-- Weekly schedule: which chore each child does on which weekday.
-- weekday is 0=Sun..6=Sat; child/task slugs resolved to ids via subselects.
-- +goose StatementBegin
insert into schedule_rules (child_id, task_id, weekday)
select c.id, t.id, v.weekday
from (values
    -- Sam
    ('sam', 0, 'bed'),    ('sam', 0, 'read'),  ('sam', 0, 'room'),
    ('sam', 1, 'bed'),    ('sam', 1, 'teeth'), ('sam', 1, 'bag'),  ('sam', 1, 'hw'),    ('sam', 1, 'cat'),
    ('sam', 2, 'bed'),    ('sam', 2, 'teeth'), ('sam', 2, 'bag'),  ('sam', 2, 'hw'),    ('sam', 2, 'piano'),
    ('sam', 3, 'bed'),    ('sam', 3, 'teeth'), ('sam', 3, 'bag'),  ('sam', 3, 'hw'),    ('sam', 3, 'cat'),   ('sam', 3, 'read'),
    ('sam', 4, 'bed'),    ('sam', 4, 'teeth'), ('sam', 4, 'bag'),  ('sam', 4, 'hw'),    ('sam', 4, 'piano'),
    ('sam', 5, 'bed'),    ('sam', 5, 'teeth'), ('sam', 5, 'bag'),  ('sam', 5, 'hw'),    ('sam', 5, 'cat'),
    ('sam', 6, 'bed'),    ('sam', 6, 'room'),  ('sam', 6, 'plants'),
    -- Alex
    ('alex', 0, 'bed'),  ('alex', 0, 'read'),
    ('alex', 1, 'bed'),  ('alex', 1, 'teeth'), ('alex', 1, 'bag'), ('alex', 1, 'read'), ('alex', 1, 'dishes'),
    ('alex', 2, 'bed'),  ('alex', 2, 'teeth'), ('alex', 2, 'bag'), ('alex', 2, 'read'), ('alex', 2, 'trash'),
    ('alex', 3, 'bed'),  ('alex', 3, 'teeth'), ('alex', 3, 'bag'), ('alex', 3, 'read'), ('alex', 3, 'dishes'),
    ('alex', 4, 'bed'),  ('alex', 4, 'teeth'), ('alex', 4, 'bag'), ('alex', 4, 'read'), ('alex', 4, 'laundry'),
    ('alex', 5, 'bed'),  ('alex', 5, 'teeth'), ('alex', 5, 'bag'), ('alex', 5, 'read'), ('alex', 5, 'dishes'),
    ('alex', 6, 'bed'),  ('alex', 6, 'room')
) as v(child_slug, weekday, task_slug)
join children c on c.slug = v.child_slug
join tasks t    on t.slug = v.task_slug
on conflict (child_id, task_id, weekday) do nothing;
-- +goose StatementEnd

-- +goose Down
delete from schedule_rules;
delete from rewards where slug in ('tv30','late','dinner','icecream','movie','friend','game','sleepover');
delete from tasks where slug in ('bed','teeth','bag','hw','read','cat','room','dishes','piano','plants','trash','laundry');
delete from children where slug in ('sam','alex');
