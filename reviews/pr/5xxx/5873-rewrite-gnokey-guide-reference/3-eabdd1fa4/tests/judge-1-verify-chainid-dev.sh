#!/usr/bin/env bash
# Run: from a gno checkout:
#   gh pr checkout 5873 -R gnolang/gno && git checkout eabdd1fa4
#   go build -o /tmp/gnokey ./gno.land/cmd/gnokey
#   bash judge-1-verify-chainid-dev.sh /tmp/gnokey
#
# The multisig verify example in gno.land/cmd/gnokey/README.md pins
# `-chainid dev`. A member who signed for the testnet, as the multisig note
# tells them to, and copies that verify line gets an error on a valid
# signature; the same verify with the testnet chain ID passes.
set -u
GNOKEY=${1:?path to gnokey}
D=$(mktemp -d)
MN="source bonus chronic canvas draft south burst lottery vacant surface solve popular case indicate oppose farm nothing bullet exhibit title speed wink action roast"

printf '%s\n\n\n' "$MN" | "$GNOKEY" add --recover alice --home "$D/alice-kb" -insecure-password-stdin -quiet >/dev/null 2>&1 || { echo "add failed"; exit 2; }

"$GNOKEY" maketx send --home "$D/alice-kb" \
  -send "100000ugnot" -gas-fee 2000ugnot -gas-wanted 2000000 \
  -to g1pm60rkcvkt4j6s24vgygyfuu3c2f5gt76lqtss \
  -broadcast=false alice > "$D/tx.json" || { echo "maketx failed"; exit 2; }

# Sign for the testnet, as the multisig note says (`-chainid <chain-id>` on sign).
printf '\n\n' | "$GNOKEY" sign --tx-path "$D/tx.json" --home "$D/alice-kb" alice \
  -chainid test-chain-1 --account-number 7 --account-sequence 0 \
  -insecure-password-stdin -quiet --output-document "$D/alice-sig.json" >/dev/null 2>&1 || { echo "sign failed"; exit 2; }

echo "== verify as the README's multisig example writes it (-chainid dev)"
"$GNOKEY" verify -tx-path "$D/tx.json" -sig-path "$D/alice-sig.json" \
  -chainid dev -account-number 7 -account-sequence 0 \
  --home "$D/alice-kb" alice 2>&1; echo "exit=$?"

echo "== verify with the chain ID it was signed for"
"$GNOKEY" verify -tx-path "$D/tx.json" -sig-path "$D/alice-sig.json" \
  -chainid test-chain-1 -account-number 7 -account-sequence 0 \
  --home "$D/alice-kb" alice 2>&1 | head -1; echo "exit=${PIPESTATUS[0]}"
rm -rf "$D"
