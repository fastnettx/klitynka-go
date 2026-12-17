-- Опис схеми public без назв обмежень і порядку колонок: щоб порівнювати
-- Go- і PHP-базу (`scripts/compare-schema.sh`). Кожен рядок — один факт.

-- Колонки: тип, NULL, значення за замовчуванням (послідовності id не порівнюємо —
-- у PHP вони лишилися зі старими назвами).
select format('column %s.%s %s %s default=%s',
              c.table_name, c.column_name,
              pg_catalog.format_type(a.atttypid, a.atttypmod),
              case when c.is_nullable = 'YES' then 'null' else 'not null' end,
              case when c.column_default like 'nextval(%' then 'serial' else coalesce(c.column_default, '-') end)
from information_schema.columns c
join pg_catalog.pg_attribute a
  on a.attrelid = format('public.%I', c.table_name)::regclass and a.attname = c.column_name
where c.table_schema = 'public'
union all
-- Індекси й унікальні ключі: таблиця, колонки по порядку, унікальність.
select format('index %s(%s)%s%s',
              t.relname,
              (select string_agg(att.attname, ',' order by k.ord)
               from unnest(ix.indkey) with ordinality as k(attnum, ord)
               join pg_catalog.pg_attribute att on att.attrelid = t.oid and att.attnum = k.attnum),
              case when ix.indisprimary then ' primary' when ix.indisunique then ' unique' else '' end,
              case when ix.indpred is not null then ' where ' || pg_get_expr(ix.indpred, ix.indrelid) else '' end)
from pg_catalog.pg_index ix
join pg_catalog.pg_class t on t.oid = ix.indrelid
join pg_catalog.pg_namespace n on n.oid = t.relnamespace
where n.nspname = 'public'
union all
-- Зовнішні ключі: звідки, куди, що при видаленні.
select format('foreign %s(%s) -> %s on delete %s',
              conrelid::regclass,
              (select string_agg(att.attname, ',' order by k.ord)
               from unnest(con.conkey) with ordinality as k(attnum, ord)
               join pg_catalog.pg_attribute att on att.attrelid = con.conrelid and att.attnum = k.attnum),
              confrelid::regclass,
              case confdeltype when 'c' then 'cascade' when 'n' then 'set null' when 'r' then 'restrict'
                               when 'a' then 'no action' else confdeltype::text end)
from pg_catalog.pg_constraint con
join pg_catalog.pg_namespace n on n.oid = con.connamespace
where n.nspname = 'public' and con.contype = 'f'
union all
select format('check %s %s', conrelid::regclass, pg_get_constraintdef(con.oid))
from pg_catalog.pg_constraint con
join pg_catalog.pg_namespace n on n.oid = con.connamespace
where n.nspname = 'public' and con.contype = 'c'
order by 1;
