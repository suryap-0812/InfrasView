output "alb_dns_name" {
  description = "Public DNS name of the InfraView Application Load Balancer."
  value       = aws_lb.main.dns_name
}

output "ecs_cluster_name" {
  description = "Name of the production ECS Fargate cluster."
  value       = aws_ecs_cluster.main.name
}

output "rds_endpoint" {
  description = "PostgreSQL 17 RDS endpoint."
  value       = aws_db_instance.postgres.endpoint
}

output "artifacts_bucket_name" {
  description = "KMS-encrypted S3 bucket for OpenTofu state and plan artifacts."
  value       = aws_s3_bucket.artifacts.bucket
}

output "kms_key_arn" {
  description = "ARN of the platform KMS key."
  value       = aws_kms_key.platform.arn
}

output "ecr_repository_urls" {
  description = "Map of service names to ECR repository URLs."
  value       = { for k, v in aws_ecr_repository.services : k => v.repository_url }
}
