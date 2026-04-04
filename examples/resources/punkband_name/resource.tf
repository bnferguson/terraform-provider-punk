# Default: 3-word band name like "immediate-principled-death"
resource "punkband_name" "my_band" {}

output "band_name" {
  value = punkband_name.my_band.id
}

# Two-word band name like "terminal-meltdown"
resource "punkband_name" "short" {
  length = 2
}

# Underscore separated: "casually_hostile_cremation"
resource "punkband_name" "underscored" {
  separator = "_"
}

# With a prefix: "the-systematic-collapse"
resource "punkband_name" "the_band" {
  prefix = "the"
  length = 2
}

# Epic 4-word name: "permanently-catastrophic-terminal-void"
resource "punkband_name" "epic" {
  length = 4
}

# Recreates when the version changes
resource "punkband_name" "versioned" {
  keepers = {
    version = "1.0.0"
  }
}
