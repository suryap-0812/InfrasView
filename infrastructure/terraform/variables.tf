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
  description = "Container image tag deployed to ECS Fargate."
  type        = string
  default     = "latest"
}
