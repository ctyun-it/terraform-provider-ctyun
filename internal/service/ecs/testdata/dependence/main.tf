resource "ctyun_vpc" "vpc_test" {
  name        = "tf-vpc-for-ecs"
  cidr        = "192.168.0.0/16"
  description = "terraform测试使用"
  enable_ipv6 = true
}

resource "ctyun_subnet" "subnet_test" {
  vpc_id      = ctyun_vpc.vpc_test.id
  name        = "tf-subnet-for-ecs"
  cidr        = "192.168.1.0/24"
  description = "terraform测试使用"
  dns = [
    "114.114.114.114",
    "8.8.8.8",
  ]
  enable_ipv6 = true
}

resource "ctyun_security_group" "security_group_test" {
  vpc_id      = ctyun_vpc.vpc_test.id
  name        = "tf-sg-for-ecs"
  description = "terraform测试使用"
}

resource "ctyun_ecs_affinity_group" "affinity_group_test" {
  name   = "tf-affinity-group-for-ecs"
  policy = "anti-affinity"
}

resource "ctyun_keypair" "keypair_test" {
  name       = "tf-keypair-for-ecs"
  public_key = "ssh-rsa AAAAB3NzaC1yc2EAAAADAQABAAABAQDAjUnAnTid4wmVtajSmElMtH03OvOyY81ybfswbUu9Gt83DVVzDnwb3rcQW1us8SeKm/gRINkgdrRAgfXAmTKR7AorYtWWc/tzb6kcDpL2E8Qk+n6cyFAxXNoX2vXBr4kC9wz1uwjGyxoSlpHLIpscfI0Ef652gMlSyfODehAJHj3JPMr8pvtPIUqsZI3JOGTUzxaA2JVC0LxQegphYYf2TxGd9GLRUv1p/0BUAPCMg1NaITXNVEj3A11hk1nrFoJMmvIwIUkLmRuQcxuNAdxeLB7GXXVjKpnKIJL4L64dyA9GWa3Gb7gCJyRaBc5UhK4hT57wmukCrldHHtdF1IJr"
}

resource "ctyun_keypair" "keypair_test2" {
  name       = "tf-keypair-for-ecs2"
  public_key = "ssh-rsa AAAAB3NzaC1yc2EAAAADAQABAAABAQDAjUnAnTid4wmVtajSmElMtH03OvOyY81ybfswbUu9Gt83DVVzDnwb3rcQW1us8SeKm/gRINkgdrRAgfXAmTKR7AorYtWWc/tzb6kcDpL2E8Qk+n6cyFAxXNoX2vXBr4kC9wz1uwjGyxoSlpHLIpscfI0Ef652gMlSyfODehAJHj3JPMr8pvtPIUqsZI3JOGTUzxaA2JVC0LxQegphYYf2TxGd9GLRUv1p/0BUAPCMg1NaITXNVEj3A11hk1nrFoJMmvIwIUkLmRuQcxuNAdxeLB7GXXVjKpnKIJL4L64dyA9GWa3Gb7gCJyRaBc5UhK4hT57wmukCrldHHtdF1IJr"
}

data "ctyun_images" "image_test" {
  name       = "CentOS Linux 8.4"
  visibility = "public"
  page_no    = 1
  page_size  = 10
}

data "ctyun_ecs_flavors" "ecs_flavor_test" {
  cpu    = 2
  ram    = 4
  arch   = "x86"
}

data "ctyun_ecs_flavors" "ecs_flavor_test2" {
  cpu    = 4
  ram    = 8
  arch   = "x86"
}

locals {
  available_flavor = [for f in data.ctyun_ecs_flavors.ecs_flavor_test.flavors : f if f.available == true][0]
  available_flavor2 = [for f in data.ctyun_ecs_flavors.ecs_flavor_test2.flavors : f if f.available == true][0]
}

resource "ctyun_ecs" "ecs_test" {
  instance_name       = "tf-ecs-for-snapshot"
  display_name        = "tf-ecs-for-snapshot1"
  flavor_id           = local.available_flavor.id
  image_id            = data.ctyun_images.image_test.images[0].id
  system_disk_type    = "SATA"
  system_disk_size    = 40
  vpc_id              = ctyun_vpc.vpc_test.id
  password            = var.password
  # cycle_type          = "month"
  # cycle_count = 1
  cycle_type          = "on_demand"
  subnet_id           = ctyun_subnet.subnet_test.id
  # is_destroy_instance = true
  labels = [
    {
      key   = "environment"
      value = "test"
    }
  ,
    {
      key   = "project"
      value = "terraform"
    }
  ,
    {
      key   = "a"
      value = "b"
    }
  ,
    {
      key   = "c"
      value = "d"
    }
  ]
}


resource "ctyun_ebs" "ebs_test" {
  count      = 3
  name       = "ecs-data-volume${count.index+1}"
  mode       = "vbd"
  type       = "SATA"
  size       = 60
  cycle_type = "on_demand"
}

variable "password" {
  type      = string
  sensitive = true
}

# 查询网络接口资源
resource "ctyun_port" "ecs_port_for_association_test" {
  name                       = "ecs_port_for_association_test"
  description                = "ecs_port_for_association_test"
  subnet_id                  = ctyun_subnet.subnet_test.id
  security_group_ids        = [ctyun_security_group.security_group_test.id]
  secondary_private_ip_count = 1
}

resource "ctyun_ecs_backup_repo" "test" {
  name = "ctyun_ecs_backup_repo_test_for_terraform"
  cycle_count = "1"
  cycle_type  = "month"
}