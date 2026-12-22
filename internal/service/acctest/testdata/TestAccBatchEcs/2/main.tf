# 创建vpc
resource "ctyun_vpc" "vpc_test" {
  name        = "vpc-for-ecs"
  cidr        = "192.168.0.0/16"
  description = "terraform测试使用"
  enable_ipv6 = true
}

# 在vpc下创建子网
resource "ctyun_subnet" "subnet_test" {
  vpc_id      = ctyun_vpc.vpc_test.id
  name        = "subnet-for-ecs"
  cidr        = "192.168.1.0/24"
  description = "terraform测试使用"
  dns = [
    "114.114.114.114",
    "8.8.8.8",
  ]
  enable_ipv6 = true
  lifecycle {
    ignore_changes = [vpc_id]
  }
}

# 查询可用镜像
data "ctyun_images" "image_test" {
  name       = "CentOS Linux 8.4"
  visibility = "public"
  page_no    = 1
  page_size  = 10
}

# 查询可用规格
data "ctyun_ecs_flavors" "ecs_flavor_test" {
  cpu    = 2
  ram    = 4
  arch   = "x86"
}

locals {
  available_flavor = [for f in data.ctyun_ecs_flavors.ecs_flavor_test.flavors : f if f.available == true][0]
}

# 创建密钥对
resource "ctyun_keypair" "keypair_test" {
  name       = "keypair-for-vm"
  public_key = "ssh-rsa AAAAB3NzaC1yc2EAAAADAQABAAABAQDAjUnAnTid4wmVtajSmElMtH03OvOyY81ybfswbUu9Gt83DVVzDnwb3rcQW1us8SeKm/gRINkgdrRAgfXAmTKR7AorYtWWc/tzb6kcDpL2E8Qk+n6cyFAxXNoX2vXBr4kC9wz1uwjGyxoSlpHLIpscfI0Ef652gMlSyfODehAJHj3JPMr8pvtPIUqsZI3JOGTUzxaA2JVC0LxQegphYYf2TxGd9GLRUv1p/0BUAPCMg1NaITXNVEj3A11hk1nrFoJMmvIwIUkLmRuQcxuNAdxeLB7GXXVjKpnKIJL4L64dyA9GWa3Gb7gCJyRaBc5UhK4hT57wmukCrldHHtdF1IJr"
}

# 开通10台按需云主机
resource "ctyun_ecs" "ecs_test" {
  count            = 5
  instance_name    = "ds-ecs-${count.index + 1}"
  display_name     = "ds-ecs-${count.index + 1}"
  flavor_id        = local.available_flavor.id
  image_id         = data.ctyun_images.image_test.images[0].id
  system_disk_type = "SATA"
  system_disk_size = 40
  vpc_id           = ctyun_vpc.vpc_test.id
  cycle_type       = "on_demand"
  subnet_id        = ctyun_subnet.subnet_test.id
  key_pair_name    = ctyun_keypair.keypair_test.name
  lifecycle {
    ignore_changes = [vpc_id, subnet_id]
  }
}

# 创建一批包周期云硬盘
resource "ctyun_ebs" "ebs_test" {
  count = 5
  name       = "ebs-for-vm-${count.index + 1}"
  mode       = "vbd"
  type       = "SATA"
  size       = 60
  cycle_type = "month"
  cycle_count = 1
}

# 和云主机进行绑定
resource "ctyun_ebs_association_ecs" "asso" {
  count = 5
  instance_id = ctyun_ecs.ecs_test[count.index].id
  ebs_id      = ctyun_ebs.ebs_test[count.index].id
}
