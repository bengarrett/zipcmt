class Zipcmt < Formula
  desc "Zip Comment, the file comment viewer and extractor"
  homepage "https://github.com/bengarrett/zipcmt"
  url "https://github.com/bengarrett/zipcmt/archive/refs/tags/v1.5.2.tar.gz"
  sha256 "04fadfebe5d188cee6073807cd4ee4fd3c8de1da7c9046556e21dd68944a4c50"
  version "1.5.2"
  license "LGPL-3.0-only"

  @commit = "b3fb00569856a262b3cbefe443f258f429876458"
  @build_date = "2026-12-08T20:48:52+11:00"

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
