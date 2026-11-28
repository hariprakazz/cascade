class Cascade < Formula
  desc "Detects which packages in a monorepo are affected by a git change"
  homepage "https://github.com/hariprakazz/cascade"
  version "0.1.3"
  license "MIT"

  on_macos do
    on_arm do
      url "https://github.com/hariprakazz/cascade/releases/download/v0.1.3/cascade_Darwin_arm64.tar.gz"
      sha256 "9b32ee4a82624c6ce55b7e9f545cebcdfeee728b9b6b335d56a79a9b35fc399e"
    end
    on_intel do
      url "https://github.com/hariprakazz/cascade/releases/download/v0.1.3/cascade_Darwin_x86_64.tar.gz"
      sha256 "02f3e667a96a875c7831da5e29f7202d154b95ff90cabd50b6a49dff54cd2636"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/hariprakazz/cascade/releases/download/v0.1.3/cascade_Linux_arm64.tar.gz"
      sha256 "aed720d2b8cf37681601da4c07fc404e04717d92135a0838dba8c9b520af4134"
    end
    on_intel do
      url "https://github.com/hariprakazz/cascade/releases/download/v0.1.3/cascade_Linux_x86_64.tar.gz"
      sha256 "50d946c61533f2dd0d8e19757731411a6399bbc5d870b9add385865570206cdb"
    end
  end

  def install
    bin.install "cascade"
  end

  test do
    system "#{bin}/cascade", "--help"
  end
end
