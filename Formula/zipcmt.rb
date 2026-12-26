class Zipcmt < Formula
  desc "Zip Comment, the file comment viewer and extractor"
  homepage "https://github.com/bengarrett/zipcmt"
  url "https://github.com/bengarrett/zipcmt/archive/refs/tags/v1.6.3.tar.gz"
  sha256 "1ad084b78361f2169b0dc3e4b7790b669ddaa8f04c766b0c793f936f785e2940"
  version "1.6.3"
  license "LGPL-3.0-only"

  @commit = "ce57edbf69e118f955023c9818892be783108c62"
  @build_date = "2026-12-26T11:28:36+10:00"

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
