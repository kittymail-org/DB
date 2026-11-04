{
  description = "Minimal Go development environment";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
  inputs.flake-utils.url = "github:numtide/flake-utils";

  outputs =
    {
      self,
      nixpkgs,
      flake-utils,
    }:
    flake-utils.lib.eachDefaultSystem (
      system:
      let
        pkgs = nixpkgs.legacyPackages.${system};
      in
      {
        devShells.default = pkgs.mkShell {
          packages = with pkgs; [
            go
            postgresql
          ];

          shellHook = ''
            export PATH="$PATH:$(go env GOPATH)/bin"

            export PGDATA="$PWD/.postgres-data"
            export PGHOST="$PWD/.postgres-socket"
            export PGPORT=5432

            mkdir -p "$PGDATA" "$PGHOST"

            if [ ! -f "$PGDATA/PG_VERSION" ]; then
              initdb --auth=trust --username=postgres
            fi

            if ! pg_ctl status -D "$PGDATA" > /dev/null 2>&1; then
              pg_ctl start -D "$PGDATA" -o "-k $PGHOST -p $PGPORT" -l "$PGDATA/server.log"
            fi

            if ! psql -h "$PGHOST" -p "$PGPORT" -U postgres -tAc \
              "SELECT 1 FROM pg_roles WHERE rolname='APP'" | grep -q 1; then
              createuser -h "$PGHOST" -p "$PGPORT" -U postgres APP
            fi

            if ! psql -h "$PGHOST" -p "$PGPORT" -U postgres -tAc \
              "SELECT 1 FROM pg_database WHERE datname='APP'" | grep -q 1; then
              createdb -h "$PGHOST" -p "$PGPORT" -U postgres -O APP APP
            fi
          '';
        };
      }
    );
}
