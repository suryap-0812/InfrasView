resource "aws_kms_key" "platform" {
  description             = "${var.project_name}-${var.environment} platform encryption key"
  deletion_window_in_days = 30
  enable_key_rotation     = true
}

resource "aws_kms_alias" "platform" {
  name          = "alias/${var.project_name}-${var.environment}"
  target_key_id = aws_kms_key.platform.key_id
}
