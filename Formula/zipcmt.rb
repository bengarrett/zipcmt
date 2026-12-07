class Zipcmt < Formula
  desc "Zip Comment, the file comment viewer and extractor"
  homepage "https://github.com/bengarrett/zipcmt"
  url "https://github.com/bengarrett/zipcmt/archive/refs/tags/v1.4.10.tar.gz"
  sha256 "abd081d20605e11c530deb2ef7ea9c329f7d330230a5678a85701913e3f85691"
  version "1.4.10"
  license "LGPL-3.0-only"

  @commit = "089997c563f0c02d5ae3beab49991c9f0b8141f5"
  @build_date = "2026-12-07T13:39:31+11:00"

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
