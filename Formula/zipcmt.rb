class Zipcmt < Formula
  desc "Zip Comment, the file comment viewer and extractor"
  homepage "https://github.com/bengarrett/zipcmt"
  url "https://github.com/bengarrett/zipcmt/archive/refs/tags/v1.5.4.tar.gz"
  sha256 "831d16e5cdcc35095d5554c637dd627ca78b47416e2ce6c5617e29a9d12740f5"
  version "1.5.4"
  license "LGPL-3.0-only"

  @commit = "c8188662a710574927a8bec7a50f808df424913f"
  @build_date = "2026-12-23T22:08:37+11:00"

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
