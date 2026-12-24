class Zipcmt < Formula
  desc "Zip Comment, the file comment viewer and extractor"
  homepage "https://github.com/bengarrett/zipcmt"
  url "https://github.com/bengarrett/zipcmt/archive/refs/tags/v1.6.0.tar.gz"
  sha256 "02a7f77fe6c0e25dc010bcc340b942522d1e3481a2251f43d73f50da1ba628a2"
  version "1.6.0"
  license "LGPL-3.0-only"

  @commit = "c6f3f4eef7ee363eff9a271910a1b8f7b8fab055"
  @build_date = "2026-12-25T08:21:35+11:00"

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
