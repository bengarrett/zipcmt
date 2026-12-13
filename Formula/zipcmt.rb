class Zipcmt < Formula
  desc "Zip Comment, the file comment viewer and extractor"
  homepage "https://github.com/bengarrett/zipcmt"
  url "https://github.com/bengarrett/zipcmt/archive/refs/tags/v1.5.3.tar.gz"
  sha256 "ff5f54771ada9727cf68e8f95971f484a5da83f2a1f121bd4e356ef14de205dd"
  version "1.5.3"
  license "LGPL-3.0-only"

  @commit = "237cd49657899c8df75b0b4466d2781ae0cd2bc6"
  @build_date = "2026-12-13T18:28:11+11:00"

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
