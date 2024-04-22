variable "aws_region" {
  description = "AWS region for all resources."

  type    = string
  default = "us-east-2"
}

variable "domain" {
  description = "Root domain to use for subdomain deployments."
  type = string
}

variable "subdomain" {
  description = "The subdomain to append to the domain. Used for testing environments."
  type = string
  default = ""
}

variable "allowed_ips" {
  description = "The IPs allowed to connect to the domain."

  type = list(string)
  default = []
}

variable "username" {
    type = string
    default = "tar"
}

variable "log_level" {
  type    = string
  default = "INFO"
}