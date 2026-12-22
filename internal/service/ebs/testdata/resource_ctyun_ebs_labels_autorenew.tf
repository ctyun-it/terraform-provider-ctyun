resource "ctyun_ebs" "%[1]s" {
  name        = "%[2]s"
  mode        = "vbd"
  type        = "SATA"
  size        = %[3]d
  cycle_type  = "month"
  cycle_count = 1
  auto_renew  = %[4]s
  %[5]s
}
