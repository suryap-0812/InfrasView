terraform {
  required_version = ">= 1.6.0"
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.0"
    }
  }
}

provider "aws" {
  region = "eu-north-1"
}

resource "aws_vpc" "vpc_main" {
  cidr_block           = "10.0.0.0/16"
  enable_dns_hostnames = true
  tags = {
    Name = "Main VPC"
    ManagedBy = "InfraView"
  }
}

resource "aws_security_group" "sg_web" {
  name        = "web-sg"
  description = "Managed by InfraView"
  vpc_id      = aws_vpc.vpc_main.id
  ingress {
    from_port   = 443
    to_port     = 443
    protocol    = "tcp"
    cidr_blocks = ["10.0.0.0/16"]
  }
  egress {
    from_port   = 0
    to_port     = 0
    protocol    = "-1"
    cidr_blocks = ["0.0.0.0/0"]
  }
  tags = {
    Name = "Web Security Group"
    ManagedBy = "InfraView"
  }
}

resource "aws_s3_bucket" "s3_bucket_3" {
  bucket = "infraview-demo-bucket-001"
  tags = {
    Name = "S3 Bucket 3"
    ManagedBy = "InfraView"
  }
}

