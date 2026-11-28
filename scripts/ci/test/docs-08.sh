#!/bin/bash
echo "$LATEST" > .nvmrc
jq --arg version "$LATEST" 'if .engines then .engines.node = ">=" + $version else . + {engines: {node: ">=" + $version}} end' web/package.json > web/package.json.tmp && mv web/package.json.tmp web/package.json
sed -i "s/node-version: \"26\"/node-version: \"$LATEST\"/" .github/workflows/ci.yml
sed -i "s/node-version: '24'/node-version: '$LATEST'/" .github/workflows/ci.yml
