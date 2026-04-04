# Trash the system: 5 seconds CPU burn, 64 MiB allocation
resource "punk_trash" "the_system" {}

# Trash something that really needs trashing
resource "punk_trash" "the_patriarchy" {
  cpu_seconds = 30
  memory_mb   = 512
}

# Trash it again when the version changes
resource "punk_trash" "the_bourgeoisie" {
  cpu_seconds = 5
  memory_mb   = 128

  keepers = {
    version = "2.0.0"
  }
}
