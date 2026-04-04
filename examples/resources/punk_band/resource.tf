# Default: 3-word band name like "immediate-principled-death"
resource "punk_band" "my_band" {}

output "band_name" {
  value = punk_band.my_band.id
}

# Two-word band name like "terminal-meltdown"
resource "punk_band" "short" {
  length = 2
}

# Underscore separated: "casually_hostile_cremation"
resource "punk_band" "underscored" {
  separator = "_"
}

# With a prefix: "the-systematic-collapse"
resource "punk_band" "the_band" {
  prefix = "the"
  length = 2
}

# Wordy 4-word name: "permanently-catastrophic-terminal-void"
resource "punk_band" "wordy" {
  length = 4
}

# Recreates when the version changes
resource "punk_band" "versioned" {
  keepers = {
    version = "1.0.0"
  }
}
