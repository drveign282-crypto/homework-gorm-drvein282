create table transactions
(
    id              bigint unsigned auto_increment
        primary key,
    from_account_id bigint unsigned not null,
    to_account_id   bigint unsigned not null,
    amount          decimal(10, 2)  not null
);

INSERT INTO blog.transactions (id, from_account_id, to_account_id, amount) VALUES (1, 1, 2, 100.00);
