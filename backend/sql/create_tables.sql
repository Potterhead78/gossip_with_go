CREATE TABLE users (
    userID          serial PRIMARY KEY,
    username        varchar(50) NOT NULL UNIQUE,
    passwordHash    varchar(250) NOT NULL,
    createdAt       timestamptz NOT NULL DEFAULT NOW()
);

CREATE TABLE topic (
    topicID        serial PRIMARY KEY,
    moderatorID    int NOT NULL,
    name           varchar(50) NOT NULL UNIQUE,
    description    varchar(500) NOT NULL,
    createdAt      timestamptz NOT NULL DEFAULT NOW(),
    deletedAt      timestamptz,

    FOREIGN KEY (moderatorID) REFERENCES users(userID)
);

CREATE TABLE post (
    postID       serial PRIMARY KEY,
    topicID      int NOT NULL,
    authorID     int,
    title        varchar(250) NOT NULL,
    body         varchar(500) NOT NULL,
    createdAt    timestamptz NOT NULL DEFAULT NOW(),
    updated      boolean NOT NULL DEFAULT FALSE,
    deletedAt    timestamptz,

    FOREIGN KEY (topicID) REFERENCES topic(topicID),
    FOREIGN KEY (authorID) REFERENCES users(userID)
);

CREATE TABLE comment (
    commentID    serial PRIMARY KEY,
    postID       int NOT NULL,
    authorID     int,
    parentID     int,
    body         varchar(500) NOT NULL,
    createdAt    timestamptz NOT NULL DEFAULT NOW(),
    updated      boolean NOT NULL DEFAULT FALSE,
    deletedAt    timestamptz,

    UNIQUE (commentID, postID),

    FOREIGN KEY (postID) REFERENCES post(postID),
    FOREIGN KEY (authorID) REFERENCES users(userID),
    FOREIGN KEY (parentID, postID) REFERENCES comment(commentID, postID)
);


CREATE TABLE post_vote (
    postID    int NOT NULL,
    userID    int NOT NULL,
    value     boolean NOT NULL,

    PRIMARY KEY (postID, userID),
    FOREIGN KEY (postID) REFERENCES post(postID),
    FOREIGN KEY (userID) REFERENCES users(userID)
);

CREATE TABLE comment_vote (
    commentID    int NOT NULL,
    userID       int NOT NULL,
    value        boolean NOT NULL,

    PRIMARY KEY (commentID, userID),
    FOREIGN KEY (commentID) REFERENCES comment(commentID),
    FOREIGN KEY (userID) REFERENCES users(userID)
);

CREATE TABLE auth_session (
    jwt          UUID PRIMARY KEY,
    userID       int NOT NULL,
    createdAt    timestamptz NOT NULL DEFAULT NOW(),
    expiresAt    timestamptz NOT NULL,
    revokedAt    timestamptz,

    FOREIGN KEY (userID) REFERENCES users(userID)    
);

