class Zipcmt < Formula
  desc "Zip Comment, the file comment viewer and extractor"
  homepage "https://github.com/bengarrett/zipcmt"
  url "https://github.com/bengarrett/zipcmt/archive/refs/tags/v1.5.1.tar.gz"
  sha256 "2f5530141a914b0ae866212bade4cfa4ec2ca7420a185b269f93ec3040b66a0b"
  version "1.5.1"
  license "LGPL-3.0-only"

  @commit = "b3fd47e22f065de89dfe516b0c27eee07c42634b"
  @build_date = "2026-12-08T08:49:12+11:00"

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
