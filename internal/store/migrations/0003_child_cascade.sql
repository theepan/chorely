-- +goose Up

-- Removing a child must take their materialized assignments and spend ledger
-- with them, so the parent "Kids" manager can delete a kid cleanly.
alter table task_assignments drop constraint task_assignments_child_id_fkey;
alter table task_assignments
    add constraint task_assignments_child_id_fkey
    foreign key (child_id) references children(id) on delete cascade;

alter table redemptions drop constraint redemptions_child_id_fkey;
alter table redemptions
    add constraint redemptions_child_id_fkey
    foreign key (child_id) references children(id) on delete cascade;

-- +goose Down
alter table task_assignments drop constraint task_assignments_child_id_fkey;
alter table task_assignments
    add constraint task_assignments_child_id_fkey
    foreign key (child_id) references children(id);

alter table redemptions drop constraint redemptions_child_id_fkey;
alter table redemptions
    add constraint redemptions_child_id_fkey
    foreign key (child_id) references children(id);
