class Vibecopy < Formula
  desc "Smart clipboard formatter for terminal output"
  homepage "https://github.com/theshanelynch/vibe-copy"
  url "https://github.com/theshanelynch/vibe-copy/archive/refs/tags/v0.1.0.tar.gz"
  # Compute after tagging v0.1.0:
  #   curl -sL https://github.com/theshanelynch/vibe-copy/archive/refs/tags/v0.1.0.tar.gz | shasum -a 256
  sha256 "REPLACE_AFTER_TAG_v0.1.0"
  license "MIT"

  depends_on "go" => :build

  def install
    system "go", "build",
           *std_go_args(ldflags: "-s -w -X main.Version=#{version}")
  end

  service do
    run [opt_bin/"vibecopy", "--daemon"]
    keep_alive true
    log_path "/tmp/vibecopy.log"
    error_log_path "/tmp/vibecopy.log"
    process_type :interactive
  end

  test do
    assert_match "vibecopy v#{version}", shell_output("#{bin}/vibecopy --version")
  end

  def caveats
    <<~EOS
      vibecopy needs macOS Accessibility permission to register the Opt+C
      global hotkey. On first run, vibecopy will show a dialog with a button
      that opens the right Settings pane.

      Start the daemon now with:
        brew services start vibecopy

      Then in any app: select text, Cmd+C (normal copy), Opt+C (clean),
      Cmd+V (paste). A macOS notification confirms what was cleaned.

      Logs: tail -f /tmp/vibecopy.log
    EOS
  end
end
