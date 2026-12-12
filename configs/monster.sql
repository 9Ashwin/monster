-- Monster schema for MySQL 8. Intended for a fresh database (init script or
-- `mysql monster < configs/monster.sql`). Demo rows live in configs/seed.sql.

SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

CREATE TABLE IF NOT EXISTS `casbin_rule` (
  `id`    BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `ptype` VARCHAR(100) NULL,
  `v0`    VARCHAR(100) NULL,
  `v1`    VARCHAR(100) NULL,
  `v2`    VARCHAR(100) NULL,
  `v3`    VARCHAR(100) NULL,
  `v4`    VARCHAR(100) NULL,
  `v5`    VARCHAR(100) NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_casbin_rule` (`ptype`, `v0`, `v1`, `v2`, `v3`, `v4`, `v5`)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4;

CREATE TABLE IF NOT EXISTS `uc_user` (
  `id`        BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `username`  VARCHAR(255) NOT NULL,
  `password`  VARCHAR(255) NOT NULL,
  `nickname`  VARCHAR(30)  NOT NULL,
  `email`     VARCHAR(256) NOT NULL,
  `phone`     VARCHAR(16)  NOT NULL,
  `status`    VARCHAR(64)  NULL COMMENT 'registered, active, disabled, blacklisted, locked, deleted',
  `createdAt` TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updatedAt` TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `username` (`username`)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4;

CREATE TABLE IF NOT EXISTS `sms_template` (
  `id`            BIGINT NOT NULL AUTO_INCREMENT,
  `template_name` VARCHAR(255) NOT NULL,
  `template_code` VARCHAR(255) NOT NULL,
  `type`          VARCHAR(50)  NOT NULL COMMENT 'COMMON_MESSAGE or VERIFICATION_MESSAGE',
  `content`       TEXT         NOT NULL,
  `sign`          VARCHAR(200) NULL DEFAULT '',
  `provider`      VARCHAR(50)  NULL,
  `region`        VARCHAR(50)  NULL COMMENT 'country/region',
  `providers`     VARCHAR(50)  NULL COMMENT 'comma-separated provider order',
  `created_at`    DATETIME     NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at`    DATETIME     NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_template_code` (`template_code`)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4;

CREATE TABLE IF NOT EXISTS `sms_configuration` (
  `id`            BIGINT NOT NULL AUTO_INCREMENT,
  `config_key`    VARCHAR(255) NOT NULL,
  `config_value`  TEXT         NOT NULL,
  `template_code` VARCHAR(64)  NOT NULL,
  `order`         TINYINT      NULL DEFAULT 0,
  `create_at`     DATETIME     NULL DEFAULT CURRENT_TIMESTAMP,
  `update_at`     DATETIME     NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_template_code` (`template_code`)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4;

CREATE TABLE IF NOT EXISTS `sms_history` (
  `id`                  BIGINT NOT NULL AUTO_INCREMENT,
  `mobile`              VARCHAR(255) NULL,
  `send_time`           DATETIME     NULL,
  `status`              VARCHAR(255) NULL,
  `content`             VARCHAR(255) NULL,
  `code`                VARCHAR(255) NULL,
  `message`             VARCHAR(255) NULL,
  `message_id`          VARCHAR(255) NULL,
  `message_template_id` BIGINT       NULL,
  `report`              MEDIUMTEXT   NULL,
  `created_at`          TIMESTAMP    NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at`          TIMESTAMP    NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_mobile_send_time` (`mobile`, `send_time`),
  KEY `idx_message_id` (`message_id`)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4;

CREATE TABLE IF NOT EXISTS `sms_interaction` (
  `id`             BIGINT NOT NULL AUTO_INCREMENT,
  `interaction_id` VARCHAR(100) NOT NULL,
  `mobile`         VARCHAR(30)  NOT NULL,
  `content`        VARCHAR(100) NOT NULL,
  `param`          VARCHAR(50)  NULL,
  `provider`       VARCHAR(20)  NULL,
  `account`        VARCHAR(20)  NULL,
  `receive_time`   DATETIME     NULL,
  `created_at`     DATETIME     NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at`     DATETIME     NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `INDEX_INTERACTION_ID` (`interaction_id`),
  KEY `INDEX_MOBILE_AND_CONTENT` (`mobile`, `content`)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4;

SET FOREIGN_KEY_CHECKS = 1;
