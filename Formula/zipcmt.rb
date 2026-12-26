class Zipcmt < Formula
  desc "Zip Comment, the file comment viewer and extractor"
  homepage "https://github.com/bengarrett/zipcmt"
  url "https://github.com/bengarrett/zipcmt/archive/refs/tags/v1.6.2.tar.gz"
  sha256 "f9c90296d2a5e18a07bfbd4d72552c2afd5f0c35cf4193f8ae4188190bb96368"
  version "1.6.2"
  license "LGPL-3.0-only"

  @commit = "05c399641240904930f4ea132eaf41a6f449c885"
  @build_date = "2026-12-26T11:10:13+10:00"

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
