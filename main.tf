terraform {
  cloud {
    organization = "densestvoid"

    workspaces {
      project = "tar"
      tags    = ["tar"]
    }
  }

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.35"
    }
    random = {
      source  = "hashicorp/random"
      version = "~> 3.6.0"
    }
    archive = {
      source  = "hashicorp/archive"
      version = "~> 2.4.0"
    }
  }

  required_version = ">= 1.2.0"
}

provider "aws" {
  region = var.aws_region
  default_tags {
    tags = {
      Project    = "tar"
      Deployment = "${terraform.workspace}"
    }
  }
}

# Define the VPC
resource "aws_vpc" "vpc" {
  cidr_block = "10.0.0.0/16"
}

resource "aws_subnet" "vpc_subnet_1" {
  vpc_id            = aws_vpc.vpc.id
  cidr_block        = "10.0.0.0/17"
  availability_zone = "${var.aws_region}a"
}

resource "aws_subnet" "vpc_subnet_2" {
  vpc_id            = aws_vpc.vpc.id
  cidr_block        = "10.0.128.0/17"
  availability_zone = "${var.aws_region}b"
}

resource "aws_db_subnet_group" "vpc_subnet_group" {
  subnet_ids = [
    aws_subnet.vpc_subnet_1.id,
    aws_subnet.vpc_subnet_2.id,
  ]
}

# Security Groups Traffic Routing
resource "aws_security_group" "lambda_security_group" {
  vpc_id = aws_vpc.vpc.id
}

resource "aws_security_group_rule" "lambda_security_group_egress_rule" {
  security_group_id        = aws_security_group.lambda_security_group.id
  type                     = "egress"
  protocol                 = "all"
  from_port                = 0
  to_port                  = 0
  source_security_group_id = aws_security_group.db_security_group.id
}

resource "aws_security_group" "db_security_group" {
  vpc_id = aws_vpc.vpc.id
}

resource "aws_security_group_rule" "db_security_group_ingress_rule" {
  security_group_id        = aws_security_group.db_security_group.id
  type                     = "ingress"
  protocol                 = "tcp"
  from_port                = 5432
  to_port                  = 5432
  source_security_group_id = aws_security_group.lambda_security_group.id
}

# Define the Database
resource "random_password" "db_password" {
  length  = 8
  special = true
}

resource "aws_db_instance" "tar" {
  engine         = "postgres"
  instance_class = "db.t3.micro"

  allocated_storage     = 5
  max_allocated_storage = 10

  db_name  = "tar"
  username = var.username
  password = random_password.db_password.result

  port = 5432

  vpc_security_group_ids = [aws_security_group.db_security_group.id]
  db_subnet_group_name   = aws_db_subnet_group.vpc_subnet_group.name

  apply_immediately = true
}

# Define the S3 Bucket for team imgs
resource "aws_s3_bucket" "team_image_bucket" {
    bucket = "team-images-${terraform.workspace}"
}

resource "aws_s3_bucket_cors_configuration" "team_image_bucket_cors" {
  bucket = aws_s3_bucket.team_image_bucket.id

  cors_rule {
    allowed_headers = ["*"]
    allowed_methods = ["PUT", "GET"]
    allowed_origins = ["*"]
  }
}

# Define the Lambda function
resource "aws_lambda_function" "tar" {
  function_name = "tar_${terraform.workspace}"
  runtime       = "provided.al2"
  handler       = "bootstrap"

  filename         = data.archive_file.tar.output_path
  source_code_hash = data.archive_file.tar.output_base64sha256

  role = aws_iam_role.tar_role.arn

  layers = [ "arn:aws:lambda:${var.aws_region}:753240598075:layer:LambdaAdapterLayerX86:20" ]

  vpc_config {
    security_group_ids = [aws_security_group.lambda_security_group.id]
    subnet_ids = [
      aws_subnet.vpc_subnet_1.id,
      aws_subnet.vpc_subnet_2.id,
    ]
  }

  logging_config {
    log_format            = "JSON"
    application_log_level = var.log_level
    system_log_level      = "INFO"
  }

  environment {
    variables = {
      DB_ADDR     = aws_db_instance.tar.address
      DB_PORT     = aws_db_instance.tar.port
      DB_USER = var.username
      DB_PASSWORD = random_password.db_password.result
      S3_BUCKET_NAME = aws_s3_bucket.team_image_bucket.bucket
    }
  }
}

data "archive_file" "tar" {
  type = "zip"

  source_file = "${path.module}/cmd/lambda/bootstrap"
  output_path = "${path.module}/cmd/lambda/bootstrap.zip"
}

resource "aws_iam_role" "tar_role" {
  name = "tar-role_${terraform.workspace}"

  assume_role_policy = data.aws_iam_policy_document.tar_role_assume_policy.json
}

data "aws_iam_policy_document" "tar_role_assume_policy" {
  statement {
    effect = "Allow"
    actions = [
      "sts:AssumeRole",
    ]
    principals {
      type = "Service"
      identifiers = [
        "lambda.amazonaws.com",
      ]
    }
  }
}

resource "aws_iam_role_policy_attachment" "lambda_ec2_policy_attachment" {
  policy_arn = "arn:aws:iam::aws:policy/service-role/AWSLambdaVPCAccessExecutionRole"
  role       = aws_iam_role.tar_role.name
}

data "aws_iam_policy_document" "tar_role_access_s3_image_bucket_doc" {
  statement {
    effect = "Allow"
    actions = [
      "s3:GetObject",
      "s3:PutObject",
      "s3:DeleteObject",
    ]
    resources = [ "arn:aws:s3:::${aws_s3_bucket.team_image_bucket.bucket}/*" ]
  }
}

resource "aws_iam_policy" "lambda_s3_team_images_bucket_access" {
  name = "lambda-s3-team-images-bucket-access_${terraform.workspace}"
  policy = data.aws_iam_policy_document.tar_role_access_s3_image_bucket_doc.json
}

resource "aws_iam_role_policy_attachment" "lambda_s3_team_images_bucket_access_attachment" {
  role       = aws_iam_role.tar_role.name
  policy_arn = aws_iam_policy.lambda_s3_team_images_bucket_access.arn
}

# Define the Lambda s3 event processor function
# resource "aws_lambda_function" "team_image_event_processor" {
#   function_name = "team-image-event-processor_${terraform.workspace}"
#   runtime       = "provided.al2"
#   handler       = "bootstrap"

#   filename         = data.archive_file.team_image_event_processor.output_path
#   source_code_hash = data.archive_file.team_image_event_processor.output_base64sha256

#   role = aws_iam_role.tar_role.arn

#   vpc_config {
#     security_group_ids = [aws_security_group.lambda_security_group.id]
#     subnet_ids = [
#       aws_subnet.vpc_subnet_1.id,
#       aws_subnet.vpc_subnet_2.id,
#     ]
#   }

#   logging_config {
#     log_format            = "JSON"
#     application_log_level = var.log_level
#     system_log_level      = "INFO"
#   }

#   environment {
#     variables = {
#       DB_ADDR     = aws_db_instance.tar.address
#       DB_PORT     = aws_db_instance.tar.port
#       DB_USER = var.username
#       DB_PASSWORD = random_password.db_password.result
#     }
#   }
# }

# data "archive_file" "team_image_event_processor" {
#   type = "zip"

#   source_file = "${path.module}/cmd/team-image-event-processor/bootstrap"
#   output_path = "${path.module}/cmd/team-image-event-processor/bootstrap.zip"
# }

# resource "aws_lambda_permission" "s3_execution" {
#   action        = "lambda:InvokeFunction"
#   function_name = aws_lambda_function.team_image_event_processor.function_name
#   principal     = "s3.amazonaws.com"
#   source_arn    = aws_s3_bucket.team_image_bucket.arn
# }

# resource "aws_s3_bucket_notification" "aws-lambda-trigger" {
#   bucket = aws_s3_bucket.team_image_bucket.id
#   lambda_function {
#     lambda_function_arn = aws_lambda_function.team_image_event_processor.arn
#     events              = ["s3:ObjectCreated:*", "s3:ObjectRemoved:*"]
#   }
# }

# Define the Lambda migration function
resource "aws_lambda_function" "migrate" {
  function_name = "migrate_${terraform.workspace}"
  runtime       = "provided.al2"
  handler       = "bootstrap"

  filename         = data.archive_file.migrate.output_path
  source_code_hash = data.archive_file.migrate.output_base64sha256

  role = aws_iam_role.tar_role.arn

  vpc_config {
    security_group_ids = [aws_security_group.lambda_security_group.id]
    subnet_ids = [
      aws_subnet.vpc_subnet_1.id,
      aws_subnet.vpc_subnet_2.id,
    ]
  }

  logging_config {
    log_format            = "JSON"
    application_log_level = var.log_level
    system_log_level      = "INFO"
  }

  environment {
    variables = {
      DB_ADDR     = aws_db_instance.tar.address
      DB_PORT     = aws_db_instance.tar.port
      DB_USER = var.username
      DB_PASSWORD = random_password.db_password.result
    }
  }
}

data "archive_file" "migrate" {
  type = "zip"

  source_file = "${path.module}/cmd/migration/bootstrap"
  output_path = "${path.module}/cmd/migration/bootstrap.zip"
}

resource "aws_api_gateway_rest_api" "api_gateway" {
  name          = "${terraform.workspace}"
  binary_media_types = [ "image/*", "application/json" ]
}

data "aws_iam_policy_document" "api_gateway_resource_policy" {
  count = length(var.allowed_ips) > 0 ? 1 : 0

  statement {
    effect = "Deny"

    principals {
      type = "*"
      identifiers = [ "*" ]
    }

    actions   = ["execute-api:Invoke"]
    resources = ["${aws_api_gateway_rest_api.api_gateway.execution_arn}/*/*/*"]

    condition {
      test     = "NotIpAddress"
      variable = "aws:SourceIp"
      values   = var.allowed_ips
    }
  }

  statement {
    effect = "Allow"

    principals {
      type = "*"
      identifiers = [ "*" ]
    }

    actions   = ["execute-api:Invoke"]
    resources = ["${aws_api_gateway_rest_api.api_gateway.execution_arn}/*/*/*"]
  }
}

resource "aws_api_gateway_rest_api_policy" "api_gateway_resource_policy" {
  count = length(var.allowed_ips) > 0 ? 1 : 0
  rest_api_id = aws_api_gateway_rest_api.api_gateway.id
  policy      = one(data.aws_iam_policy_document.api_gateway_resource_policy[*].json)
}

resource "aws_api_gateway_resource" "api_gateway_default_route" {
  rest_api_id = aws_api_gateway_rest_api.api_gateway.id
  parent_id   = aws_api_gateway_rest_api.api_gateway.root_resource_id
  path_part   = "{proxy+}"
}

resource "aws_api_gateway_method" "api_gateway_method_base_path" {
  rest_api_id   = aws_api_gateway_rest_api.api_gateway.id
  resource_id   = aws_api_gateway_rest_api.api_gateway.root_resource_id
  http_method   = "ANY"
  authorization = "NONE"
}

resource "aws_api_gateway_integration" "api_gateway_integration_base_path" {
  http_method = "ANY"
  connection_type = "INTERNET"
  resource_id = aws_api_gateway_rest_api.api_gateway.root_resource_id
  rest_api_id = aws_api_gateway_rest_api.api_gateway.id
  type = "AWS_PROXY"
  integration_http_method = "POST"
  passthrough_behavior = "WHEN_NO_MATCH"
  uri           = aws_lambda_function.tar.invoke_arn
}


resource "aws_api_gateway_method" "api_gateway_method" {
  rest_api_id   = aws_api_gateway_rest_api.api_gateway.id
  resource_id   = aws_api_gateway_resource.api_gateway_default_route.id
  http_method   = "ANY"
  authorization = "NONE"
}

resource "aws_api_gateway_integration" "api_gateway_integration" {
  http_method = "ANY"
  connection_type = "INTERNET"
  resource_id = aws_api_gateway_resource.api_gateway_default_route.id
  rest_api_id = aws_api_gateway_rest_api.api_gateway.id
  type = "AWS_PROXY"
  integration_http_method = "POST"
  passthrough_behavior = "WHEN_NO_MATCH"
  uri           = aws_lambda_function.tar.invoke_arn
}

resource "aws_api_gateway_deployment" "api_gateway_deployment" {
  rest_api_id = aws_api_gateway_rest_api.api_gateway.id

  triggers = {
    redeployment = sha1(jsonencode([
      aws_api_gateway_resource.api_gateway_default_route.id,
      aws_api_gateway_method.api_gateway_method.id,
      aws_api_gateway_integration.api_gateway_integration.id,
      aws_api_gateway_method.api_gateway_method_base_path.id,
      aws_api_gateway_integration.api_gateway_integration_base_path.id,
      one(aws_api_gateway_rest_api_policy.api_gateway_resource_policy[*].id),
    ]))
  }

  lifecycle {
    create_before_destroy = true
  }
}

resource "aws_api_gateway_stage" "api_gateway_stage" {
  deployment_id = aws_api_gateway_deployment.api_gateway_deployment.id
  rest_api_id   = aws_api_gateway_rest_api.api_gateway.id
  stage_name    = terraform.workspace
}

resource "aws_api_gateway_base_path_mapping" "api_gateway_mapping" {
  api_id      = aws_api_gateway_rest_api.api_gateway.id
  stage_name  = aws_api_gateway_stage.api_gateway_stage.stage_name
  domain_name = aws_acm_certificate.cert.domain_name
}

resource "aws_acm_certificate" "cert" {
  domain_name       = var.subdomain != "" ? "${var.subdomain}.${var.domain}" : var.domain
  validation_method = "DNS"
}

resource "aws_acm_certificate_validation" "cert_validation" {
  certificate_arn         = aws_acm_certificate.cert.arn
  validation_record_fqdns = [for record in aws_route53_record.route53_validation_record : record.fqdn]
}


resource "aws_api_gateway_domain_name" "api_gateway_domain" {
  regional_certificate_arn = aws_acm_certificate_validation.cert_validation.certificate_arn
  domain_name     = aws_acm_certificate.cert.domain_name

  endpoint_configuration {
    types = [ "REGIONAL" ]
  }
}

resource "aws_lambda_permission" "api_gateway_invoke_permission" {
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.tar.function_name
  principal     = "apigateway.amazonaws.com"

  source_arn = "${aws_api_gateway_rest_api.api_gateway.execution_arn}/*/*"
}

# Route 53 subdomain to API Gateway integration
data "aws_route53_zone" "route53_zone" {
  name         = var.domain
}

resource "aws_route53_record" "route53_validation_record" {
  for_each = {
    for dvo in aws_acm_certificate.cert.domain_validation_options : dvo.domain_name => {
      name   = dvo.resource_record_name
      record = dvo.resource_record_value
      type   = dvo.resource_record_type
    }
  }

  allow_overwrite = true
  name            = each.value.name
  records         = [each.value.record]
  ttl             = 60
  type            = each.value.type
  zone_id         = data.aws_route53_zone.route53_zone.zone_id
}

resource "aws_route53_record" "aws_route53_record" {
  depends_on = [ aws_acm_certificate_validation.cert_validation ]

  name    = aws_acm_certificate.cert.domain_name
  type    = "A"
  zone_id = data.aws_route53_zone.route53_zone.zone_id

  alias {
    name                   = aws_api_gateway_domain_name.api_gateway_domain.regional_domain_name
    zone_id                = aws_api_gateway_domain_name.api_gateway_domain.regional_zone_id
    evaluate_target_health = false
  }
}