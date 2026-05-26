class CleanMac < Formula
  desc "Command-line tool to clean your Mac"
  homepage "https://github.com/tools-clean-mac"
  url "https://github.com/tools-clean-mac/releases/download/v1.0.0/clean-mac-1.0.0.tar.gz"
  sha256 "REPLACE_WITH_SHA256"
  license "MIT"

  depends_on "go" => :build

  def install
    system "go", "build", "-o", "clean-mac", "."
    bin.install "clean-mac"
  end

  test do
    system "#{bin}/clean-mac", "--version"
  end
end
