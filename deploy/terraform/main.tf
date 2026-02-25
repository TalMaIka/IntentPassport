terraform {
  required_version = ">= 1.0"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.0"
    }
    kubernetes = {
      source  = "hashicorp/kubernetes"
      version = "~> 2.0"
    }
  }
}

provider "aws" {
  region = var.aws_region
}

variable "aws_region" {
  description = "AWS region"
  type        = string
  default     = "us-east-1"
}

variable "environment" {
  description = "Environment name"
  type        = string
  default     = "dev"
}

variable "cluster_name" {
  description = "EKS cluster name"
  type        = string
  default     = "intent-gate"
}

module "vpc" {
  source  = "terraform-aws-modules/vpc/aws"
  version = "~> 5.0"

  name = "intent-gate-${var.environment}"
  cidr = "10.0.0.0/16"

  azs             = ["${var.aws_region}a", "${var.aws_region}b", "${var.aws_region}c"]
  private_subnets = ["10.0.1.0/24", "10.0.2.0/24", "10.0.3.0/24"]
  public_subnets  = ["10.0.101.0/24", "10.0.102.0/24", "10.0.103.0/24"]

  enable_nat_gateway   = true
  single_nat_gateway   = var.environment == "dev"
  enable_dns_hostnames = true
  enable_dns_support   = true

  tags = {
    Environment = var.environment
    Project     = "intent-gate"
  }
}

module "eks" {
  source  = "terraform-aws-modules/eks/aws"
  version = "~> 20.0"

  cluster_name    = var.cluster_name
  cluster_version = "1.31"

  vpc_id     = module.vpc.vpc_id
  subnet_ids = module.vpc.private_subnets

  cluster_endpoint_public_access = true

  eks_managed_node_groups = {
    main = {
      instance_types = ["t3.medium"]
      min_size       = 2
      max_size       = 10
      desired_size   = 3
    }
  }

  tags = {
    Environment = var.environment
    Project     = "intent-gate"
  }
}

resource "aws_kms_key" "signing_key" {
  description             = "Intent Gate attestation signing key"
  deletion_window_in_days = 7
  key_usage               = "SIGN_VERIFY"
  customer_master_key_spec = "ECC_NIST_P256"

  tags = {
    Environment = var.environment
    Project     = "intent-gate"
  }
}

resource "aws_kms_alias" "signing_key_alias" {
  name          = "alias/intent-gate-signing-${var.environment}"
  target_key_id = aws_kms_key.signing_key.key_id
}

module "redis" {
  source = "./modules/elasticache"

  name           = "intent-gate-${var.environment}"
  vpc_id         = module.vpc.vpc_id
  subnet_ids     = module.vpc.private_subnets
  node_type      = var.environment == "dev" ? "cache.t3.micro" : "cache.r6g.large"
  num_cache_nodes = var.environment == "dev" ? 1 : 3

  tags = {
    Environment = var.environment
    Project     = "intent-gate"
  }
}

module "msk" {
  source = "./modules/msk"

  name              = "intent-gate-${var.environment}"
  vpc_id            = module.vpc.vpc_id
  subnet_ids        = module.vpc.private_subnets
  kafka_version     = "3.6.0"
  number_of_brokers = var.environment == "dev" ? 2 : 3
  instance_type     = var.environment == "dev" ? "kafka.t3.small" : "kafka.m5.large"

  tags = {
    Environment = var.environment
    Project     = "intent-gate"
  }
}

output "eks_cluster_endpoint" {
  value = module.eks.cluster_endpoint
}

output "kms_key_arn" {
  value = aws_kms_key.signing_key.arn
}

output "redis_endpoint" {
  value = module.redis.endpoint
}

output "kafka_brokers" {
  value = module.msk.bootstrap_brokers
}
