class Zipcmt < Formula
  desc "Zip Comment, the file comment viewer and extractor"
  homepage "https://github.com/bengarrett/zipcmt"
  url "https://github.com/bengarrett/zipcmt/archive/refs/tags/v1.6.1.tar.gz"
  sha256 "062bc9acc579d001d005c0958cb444a3e502f72dce3d742905bc31526a6dac16"
  version "1.6.1"
  license "LGPL-3.0-only"

  @commit = "0ede15ca3c12025a3b90a3c7139d0e2a8698bfb9"
  @build_date = "2026-12-25T09:51:15+11:00"

  livecheck do
    url :stable
    strategy :github_latest
  end

  depends_on "go" => :build

  def install
    system "go", "build", *std_go_args(ldflags: "-s -w -X main.version=#{version} -X main.commit=#{self.class.instance_variable_get('@commit')} -X main.date=#{self.class.instance_variable_get('@build_date')}")
  end

  test do
    assert_match "zipcmt", shell_output("#{bin}/zipcmt --version")
  end
end
