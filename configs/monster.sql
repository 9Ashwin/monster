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
  `id`                   BIGINT NOT NULL AUTO_INCREMENT,
  `template_name`        VARCHAR(255) NOT NULL,
  `template_code`        VARCHAR(255) NOT NULL,
  `type`                 VARCHAR(50)  NOT NULL COMMENT 'COMMON_MESSAGE or VERIFICATION_MESSAGE',
  `content`              TEXT         NOT NULL,
  `sign`                 VARCHAR(200) NULL DEFAULT '',
  `brand`                VARCHAR(100) NULL DEFAULT '',
  `provider`             VARCHAR(50)  NULL COMMENT 'primary provider',
  `providers`            VARCHAR(255) NULL COMMENT 'comma-separated fallback order',
  `token_id`             VARCHAR(255) NULL DEFAULT '',
  `user_id`              VARCHAR(255) NULL DEFAULT '',
  `ext_code`             BIGINT       NULL DEFAULT 0,
  `demander_id`          BIGINT       NULL DEFAULT 0,
  `marketing_program_id` INT          NULL DEFAULT 0,
  `message_type`         VARCHAR(20)  NOT NULL DEFAULT 'SMS',
  `region`               VARCHAR(50)  NULL DEFAULT 'CN',
  `status`               VARCHAR(30)  NOT NULL DEFAULT 'ACTIVE',
  `created_at`           DATETIME     NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at`           DATETIME     NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_template_code` (`template_code`),
  KEY `idx_template_ext_code` (`ext_code`),
  KEY `idx_template_brand` (`brand`)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4;

CREATE TABLE IF NOT EXISTS `sms_configuration` (
  `id`            BIGINT NOT NULL AUTO_INCREMENT,
  `config_key`    VARCHAR(255) NOT NULL,
  `config_value`  TEXT         NOT NULL,
  `template_code` VARCHAR(64)  NOT NULL,
  `order`         TINYINT      NULL DEFAULT 0,
  `created_at`    DATETIME     NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at`    DATETIME     NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_template_code` (`template_code`)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4;

CREATE TABLE IF NOT EXISTS `sms_history` (
  `id`                   BIGINT NOT NULL AUTO_INCREMENT,
  `mobile`               VARCHAR(255) NULL,
  `send_time`            DATETIME     NULL,
  `status`               VARCHAR(255) NULL,
  `content`              TEXT         NULL,
  `code`                 VARCHAR(255) NULL,
  `message`              VARCHAR(255) NULL,
  `message_id`           VARCHAR(255) NULL,
  `message_template_id`  BIGINT       NULL,
  `ext_code`             BIGINT       NULL DEFAULT 0,
  `brand`                VARCHAR(100) NULL DEFAULT '',
  `marketing_program_id` INT          NULL DEFAULT 0,
  `demander_id`          BIGINT       NULL DEFAULT 0,
  `provider`             VARCHAR(50)  NULL DEFAULT '',
  `message_type`         VARCHAR(20)  NULL DEFAULT 'SMS',
  `region`               VARCHAR(50)  NULL DEFAULT 'CN',
  `parts`                INT          NOT NULL DEFAULT 1,
  `report_status`        VARCHAR(50)  NULL DEFAULT '',
  `report_time`          DATETIME     NULL,
  `report`               MEDIUMTEXT   NULL,
  `created_at`           TIMESTAMP    NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at`           TIMESTAMP    NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_mobile_send_time` (`mobile`, `send_time`),
  KEY `idx_message_id` (`message_id`),
  KEY `idx_history_ext_code` (`ext_code`, `send_time`),
  KEY `idx_history_report_status` (`report_status`)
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

CREATE TABLE IF NOT EXISTS `sms_scene` (
  `id`                   BIGINT NOT NULL AUTO_INCREMENT,
  `ext_code`             BIGINT       NOT NULL,
  `account`              VARCHAR(255) NULL DEFAULT '',
  `app`                  VARCHAR(100) NOT NULL DEFAULT 'MONSTER_GATEWAY',
  `sign`                 VARCHAR(200) NULL DEFAULT '',
  `token_id`             VARCHAR(255) NULL DEFAULT '',
  `provider`             VARCHAR(50)  NULL DEFAULT '',
  `marketing_program_id` INT          NOT NULL DEFAULT 0,
  `template_code`        VARCHAR(255) NULL DEFAULT '',
  `brand`                VARCHAR(100) NULL DEFAULT '',
  `prolonged`            TINYINT(1)   NOT NULL DEFAULT 0 COMMENT '1 = long-lived template scene, 0 = campaign scene',
  `status`               VARCHAR(30)  NOT NULL DEFAULT 'ACTIVE',
  `created_at`           DATETIME     NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at`           DATETIME     NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_scene_ext_code_app` (`ext_code`, `app`),
  KEY `idx_scene_template` (`template_code`),
  KEY `idx_scene_mp` (`marketing_program_id`)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4;

CREATE TABLE IF NOT EXISTS `sms_demander` (
  `id`           BIGINT NOT NULL AUTO_INCREMENT,
  `category`     VARCHAR(100) NULL DEFAULT '',
  `brand`        VARCHAR(100) NULL DEFAULT '',
  `io`           VARCHAR(100) NOT NULL,
  `fiscal_year`  VARCHAR(20)  NULL DEFAULT '',
  `budget_owner` VARCHAR(100) NULL DEFAULT '',
  `brand_fa`     VARCHAR(100) NULL DEFAULT '',
  `created_at`   DATETIME     NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at`   DATETIME     NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_demander_io` (`io`)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4;

CREATE TABLE IF NOT EXISTS `sms_mp_brand` (
  `id`                   BIGINT NOT NULL AUTO_INCREMENT,
  `brand`                VARCHAR(100) NOT NULL,
  `name`                 VARCHAR(200) NULL DEFAULT '',
  `marketing_program_id` INT          NOT NULL DEFAULT 0,
  `is_custom`            TINYINT(1)   NOT NULL DEFAULT 0,
  `created_at`           DATETIME     NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at`           DATETIME     NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_mp_brand_program` (`marketing_program_id`),
  KEY `idx_mp_brand_brand` (`brand`)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4;

CREATE TABLE IF NOT EXISTS `sms_report_detail` (
  `id`                   BIGINT NOT NULL AUTO_INCREMENT,
  `date`                 DATE         NOT NULL,
  `month`                VARCHAR(7)   NOT NULL,
  `fiscal_year`          VARCHAR(20)  NULL DEFAULT '',
  `brand`                VARCHAR(100) NOT NULL DEFAULT '',
  `io`                   VARCHAR(100) NOT NULL DEFAULT '',
  `demander_id`          BIGINT       NOT NULL DEFAULT 0,
  `marketing_program_id` INT          NOT NULL DEFAULT 0,
  `ext_code`             BIGINT       NOT NULL DEFAULT 0,
  `provider`             VARCHAR(50)  NOT NULL DEFAULT '',
  `region`               VARCHAR(50)  NOT NULL DEFAULT '',
  `message_type`         VARCHAR(20)  NOT NULL DEFAULT '',
  `msg_delivery_num`     INT          NOT NULL DEFAULT 0,
  `msg_succeed_num`      INT          NOT NULL DEFAULT 0,
  `msg_reached_num`      INT          NOT NULL DEFAULT 0,
  `msg_parts`            INT          NOT NULL DEFAULT 0,
  `unit_price`           DECIMAL(10,4) NOT NULL DEFAULT 0,
  `cost`                 DECIMAL(14,4) NOT NULL DEFAULT 0,
  `created_at`           DATETIME     NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at`           DATETIME     NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_report_detail_group` (`date`, `ext_code`, `provider`, `message_type`, `demander_id`),
  KEY `idx_report_detail_month` (`month`),
  KEY `idx_report_detail_brand` (`brand`)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4;

CREATE TABLE IF NOT EXISTS `sms_report` (
  `id`                   BIGINT NOT NULL AUTO_INCREMENT,
  `month`                VARCHAR(7)   NOT NULL,
  `fiscal_year`          VARCHAR(20)  NULL DEFAULT '',
  `brand`                VARCHAR(100) NOT NULL DEFAULT '',
  `io`                   VARCHAR(100) NOT NULL DEFAULT '',
  `demander_id`          BIGINT       NOT NULL DEFAULT 0,
  `marketing_program_id` INT          NOT NULL DEFAULT 0,
  `provider`             VARCHAR(50)  NOT NULL DEFAULT '',
  `message_type`         VARCHAR(20)  NOT NULL DEFAULT '',
  `msg_delivery_num`     INT          NOT NULL DEFAULT 0,
  `msg_succeed_num`      INT          NOT NULL DEFAULT 0,
  `msg_reached_num`      INT          NOT NULL DEFAULT 0,
  `msg_parts`            INT          NOT NULL DEFAULT 0,
  `cost`                 DECIMAL(14,4) NOT NULL DEFAULT 0,
  `created_at`           DATETIME     NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at`           DATETIME     NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_report_group` (`month`, `brand`, `io`, `demander_id`, `provider`, `message_type`),
  KEY `idx_report_month` (`month`)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4;

SET FOREIGN_KEY_CHECKS = 1;
