variable "project_name" {
  description = "Project identifier used for resource naming."
  type        = string
  default     = "infraview"
}

variable "environment" {
  description = "Deployment environment name."
  type        = string
  default     = "production"
}

variable "aws_region" {
  description = "AWS region for the InfraView control plane."
  type        = string
  default     = "us-east-1"
}

variable "vpc_cidr" {
  description = "CIDR block for the production VPC."
  type        = string
  default     = "10.20.0.0/16"
}

variable "availability_zones" {
  description = "Two availability zones for high availability."
  type        = list(string)
  default     = ["us-east-1a", "us-east-1b"]
}

variable "db_instance_class" {
  description = "RDS PostgreSQL instance class."
  type        = string
  default     = "db.t4g.medium"
}

variable "db_name" {
  description = "PostgreSQL database name."
  type        = string
  default     = "infraview"
}

variable "db_username" {
  description = "PostgreSQL master username."
  type        = string
  default     = "infraview"
}

variable "image_tag" {
  description = "Immutable container image tag (e.g. git SHA) deployed to ECS Fargate."
  type        = string
  default     = "v0.1.0"
}

variable "acm_certificate_arn" {
  description = "Optional ARN of an existing ACM TLS certificate attached to the ALB HTTPS (443) listener. When empty, an ACM certificate is provisioned for var.domain_name."
  type        = string
  default     = ""

  validation {
    condition     = var.acm_certificate_arn == "" || can(regex("^arn:aws:acm:[a-z0-9-]+:[0-9]{12}:certificate/[a-zA-Z0-9-]+$", var.acm_certificate_arn))
    error_message = "acm_certificate_arn must be empty or a valid ACM certificate ARN."
  }
}

variable "domain_name" {
  description = "Domain name for the conditional ACM TLS certificate when acm_certificate_arn is empty."
  type        = string
  default     = "app.infraview.internal"
}
