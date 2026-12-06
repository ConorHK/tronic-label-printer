{
  description = "Tronic label printer dev shell";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  outputs =
    { self, nixpkgs, ... }:
    let
      pkgs = nixpkgs.legacyPackages.x86_64-linux;
      printerName = "L13_E982";
      printerAddr = "55:55:09:09:E9:82";
      fontsConf = pkgs.makeFontsConf { fontDirectories = [ pkgs.dejavu_fonts ]; };

      label-unwrapped = pkgs.buildGoModule {
        pname = "label";
        version = "0-unstable";
        src = ./.;
        vendorHash = "sha256-pf5TDtyRJWFvbZ2klV10M7twg0Y26DYmKxpomD4CxiM=";
        env.CGO_ENABLED = 0;
        ldflags = [
          "-s"
          "-w"
        ];
      };

      label = pkgs.symlinkJoin {
        name = "label";
        paths = [ label-unwrapped ];
        nativeBuildInputs = [ pkgs.makeWrapper ];
        postBuild = ''
          wrapProgram $out/bin/label \
            --add-flags "-once -btname ${printerName} -addr ${printerAddr}" \
            --prefix PATH : ${pkgs.lib.makeBinPath [ pkgs.bluez pkgs.fontconfig ]} \
            --set-default FONTCONFIG_FILE ${fontsConf}
        '';
      };
    in
    {
      packages.x86_64-linux = {
        inherit label;
        default = label;
      };

      devShells.x86_64-linux.default = pkgs.mkShell {
        packages = [
          self.packages.x86_64-linux.label
          pkgs.go
          pkgs.gopls
        ];
        FONTCONFIG_FILE = fontsConf;
      };
    };
}
