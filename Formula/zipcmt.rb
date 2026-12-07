class Zipcmt < Formula
  desc "Zip Comment, the file comment viewer and extractor"
  homepage "https://github.com/bengarrett/zipcmt"
  url "https://github.com/bengarrett/zipcmt/archive/refs/tags/v1.5.0.tar.gz"
  sha256 "023ea5e93f42b62a1fc0e2d3e3c2f8e417f51328f248ab4af607018e9a0c7d10"
  version "1.5.0"
  license "LGPL-3.0-only"

  @commit = "096f5e5bed05a921947372747e034d83572b2393"
  @build_date = "2026-12-07T17:01:54+11:00"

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
