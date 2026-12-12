-- Demo data for local runs and docker compose. Safe to re-apply.

INSERT INTO `sms_template`
  (`template_name`, `template_code`, `type`, `content`, `sign`, `provider`, `region`, `providers`)
VALUES
  ('Demo verification code', '100001', 'VERIFICATION_MESSAGE', '{"code":"{code}"}', 'Monster', 'dummy', 'CN', 'dummy') AS new
ON DUPLICATE KEY UPDATE
  `content` = new.`content`,
  `providers` = new.`providers`;

DELETE FROM `sms_configuration` WHERE `template_code` = '100001';

INSERT INTO `sms_configuration` (`config_key`, `config_value`, `template_code`, `order`)
VALUES
  ('MESSAGE_COUNT_FOR_TEMPLATE_PER_DAY', '1000', '100001', 1),
  ('MESSAGE_COUNT_FOR_MOBILE_PER_DAY', '5', '100001', 2),
  ('TIME_INTERVAL_FOR_MOBILE_PER_DAY', '60000', '100001', 3);
