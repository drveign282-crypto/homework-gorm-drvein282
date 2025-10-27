create table comments
(
    id      bigint unsigned auto_increment
        primary key,
    content text            not null,
    post_id bigint unsigned not null,
    constraint fk_posts_comments
        foreign key (post_id) references posts (id)
);

INSERT INTO blog.comments (id, content, post_id) VALUES (1, '评论一', 1);
INSERT INTO blog.comments (id, content, post_id) VALUES (3, '评论三', 1);
