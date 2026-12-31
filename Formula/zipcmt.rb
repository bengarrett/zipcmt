class Zipcmt < Formula
  desc "Zip Comment, the file comment viewer and extractor"
  homepage "https://github.com/bengarrett/zipcmt"
  url "https://github.com/bengarrett/zipcmt/archive/refs/tags/v1.6.4.tar.gz"
  sha256 "5261c20d1e11f178ae22d8a92f0320e113fa2c23c0b9b8f5cd70e93a64061617"
  version "1.6.4"
  license "LGPL-3.0-only"

  @commit = "ffbde7ff1e3b0dd3b3e32255492cccf457e0b935"
  @build_date = "2026-12-26T13:57:41+10:00"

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
