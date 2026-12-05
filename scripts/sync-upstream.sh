#!/usr/bin/env bash
set -euo pipefail

# Transforma um clone limpo do upstream Stirling-Tools/Stirling-PDF no fork Aurora
# usando operações simples de rm -rf, mv e cp + bypass automático das ferramentas
# que ainda não foram portadas para WASM.
#
# Uso:
#   bash scripts/sync-upstream.sh [OUTPUT_DIR] [UPSTREAM_REF] [--build]
#
# Exemplos:
#   bash scripts/sync-upstream.sh /tmp/aurora-upstream-test main --build
#   bash scripts/sync-upstream.sh /tmp/aurora-upstream-test v2.x.y

AURORA_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
OUTPUT_DIR="${1:-/tmp/aurora-upstream-sync}"
UPSTREAM_REF="${2:-main}"
RUN_BUILD="false"

for arg in "$@"; do
  if [[ "$arg" == "--build" ]]; then
    RUN_BUILD="true"
  fi
done

UPSTREAM_REPO="${UPSTREAM_REPO:-https://github.com/Stirling-Tools/Stirling-PDF.git}"
TMP_CLONE="$(mktemp -d /tmp/stirling-upstream-XXXXXX)"
trap 'rm -rf "$TMP_CLONE"' EXIT

echo "==> 1. Clonando frontend/ do upstream (${UPSTREAM_REPO} @ ${UPSTREAM_REF})..."
git clone --depth 1 --branch "$UPSTREAM_REF" --filter=blob:none --sparse "$UPSTREAM_REPO" "$TMP_CLONE"
git -C "$TMP_CLONE" sparse-checkout set frontend

echo "==> 2. Preparando diretório de saída em ${OUTPUT_DIR}..."
rm -rf "$OUTPUT_DIR"
mkdir -p "$OUTPUT_DIR"
cp -a "$TMP_CLONE/frontend/." "$OUTPUT_DIR/"

cd "$OUTPUT_DIR"

echo "==> 3. Removendo camadas proprietárias, portal/processor, desktop e legados..."
rm -rf \
  .claude \
  .storybook \
  src-tauri \
  src/processor \
  src/editor/proprietary \
  src/editor/saas \
  src/editor/cloud \
  src/editor/desktop \
  src/editor/prototypes \
  src/portal \
  src/prototypes \
  src/output.css \
  src/msalRedirect.ts \
  msal-redirect.html \
  tsconfig.*.vite.json \
  tsconfig.storybook*.json \
  .env \
  .env.* \
  scripts/build-provisioner.mjs \
  scripts/build-universal-mac-jre.sh \
  scripts/verify-bundled-jre.mjs \
  scripts/sync-portal-docs.mts \
  scripts/generate-og-image.mjs \
  scripts/og-assets \
  scripts/sample-pdf

find src -name "*.stories.*" -delete

echo "==> 4. Achatando src/editor/core -> src/..."
mkdir -p docs
if [[ -f DeveloperGuide.md ]]; then
  mv DeveloperGuide.md docs/DeveloperGuide.md
fi

if [[ -d src/editor/core ]]; then
  CORE_DIR="src/editor/core"
elif [[ -d src/core ]]; then
  CORE_DIR="src/core"
else
  echo "ERRO: não encontrei src/editor/core nem src/core no upstream."
  exit 1
fi

if [[ -d "$CORE_DIR/assets" ]]; then
  mkdir -p src/assets
  cp -a "$CORE_DIR/assets/." src/assets/
  rm -rf "$CORE_DIR/assets"
fi

if [[ -d "$CORE_DIR/tests" ]]; then
  mkdir -p tests/e2e
  for d in convert enterprise helpers live live-setup stubbed test-fixtures utils; do
    if [[ -d "$CORE_DIR/tests/$d" ]]; then
      mv "$CORE_DIR/tests/$d" tests/e2e/
    fi
  done
  mkdir -p "$CORE_DIR/i18n" "$CORE_DIR/testing"
  for f in missingTranslations.test.ts translation.test.ts translationStructure.test.ts unusedTranslations.test.ts; do
    if [[ -f "$CORE_DIR/tests/$f" ]]; then
      mv "$CORE_DIR/tests/$f" "$CORE_DIR/i18n/"
    fi
  done
  for f in failOnConsole.ts failOnConsole.test.ts; do
    if [[ -f "$CORE_DIR/tests/$f" ]]; then
      mv "$CORE_DIR/tests/$f" "$CORE_DIR/testing/"
    fi
  done
  rm -rf "$CORE_DIR/tests"
fi

if [[ -f "$CORE_DIR/setupTests.ts" ]]; then
  mkdir -p "$CORE_DIR/testing"
  mv "$CORE_DIR/setupTests.ts" "$CORE_DIR/testing/"
fi

rm -f "$CORE_DIR/tsconfig.json" "$CORE_DIR/env.test.ts"
cp -a "$CORE_DIR/." src/
rm -rf src/editor src/core \
  src/docs \
  src/components/docs \
  src/services/oneDrivePickerService.test.ts \
  scripts/stage-backend-jar.mjs \
  scripts/stage-jpdfium-natives.mjs \
  scripts/dev-update-test \
  scripts/generate-tool-api-types.mts \
  scripts/report-flaky-tests.mts \
  scripts/setup-env.mts \
  scripts/update-minor.js \
  scripts/generate-licenses.js \
  .oxfmtrc.json \
  stylelint.config.mjs

echo "==> 5. Copiando overlay exclusivo do Aurora..."
# Motor Go WASM + ponte JS <-> WASM
cp -a "$AURORA_ROOT/pdfcpu-wasm" "$OUTPUT_DIR/"
cp -a "$AURORA_ROOT/src/brain" "$OUTPUT_DIR/src/"

# Hooks WASM do Aurora (descobertos dinamicamente por @app/brain)
while IFS= read -r rel; do
  mkdir -p "$OUTPUT_DIR/$(dirname "$rel")"
  cp -a "$AURORA_ROOT/$rel" "$OUTPUT_DIR/$rel"
done < <(cd "$AURORA_ROOT" && grep -rl "@app/brain" src/ | sort)

# Infraestrutura, configs e stubs client-side do Aurora
mkdir -p "$OUTPUT_DIR/.github/workflows" "$OUTPUT_DIR/scripts" "$OUTPUT_DIR/src/services" "$OUTPUT_DIR/src/utils" "$OUTPUT_DIR/src/tools/formFill"
cp -a "$AURORA_ROOT/.github/workflows/release-wasm.yml" "$OUTPUT_DIR/.github/workflows/"
cp -a "$AURORA_ROOT/vercel.json" "$OUTPUT_DIR/"
cp -a "$AURORA_ROOT/LICENCE" "$OUTPUT_DIR/"
cp -a "$AURORA_ROOT/NOTICE" "$OUTPUT_DIR/"
cp -a "$AURORA_ROOT/README.md" "$OUTPUT_DIR/"
cp -a "$AURORA_ROOT/.gitignore" "$OUTPUT_DIR/"
cp -a "$AURORA_ROOT/vite-env.d.ts" "$OUTPUT_DIR/"
cp -a "$AURORA_ROOT/vite.config.ts" "$OUTPUT_DIR/"
cp -a "$AURORA_ROOT/vitest.config.ts" "$OUTPUT_DIR/"
cp -a "$AURORA_ROOT/oxlint.config.ts" "$OUTPUT_DIR/"
cp -a "$AURORA_ROOT/tsconfig.json" "$OUTPUT_DIR/"
cp -a "$AURORA_ROOT/scripts/fetch-wasm.mjs" "$OUTPUT_DIR/scripts/"
cp -a "$AURORA_ROOT/scripts/bypass-tool.ts" "$OUTPUT_DIR/scripts/"
cp -a "$AURORA_ROOT/src/global.d.ts" "$OUTPUT_DIR/src/"
cp -a "$AURORA_ROOT/src/routes/docsRoute.ts" "$OUTPUT_DIR/src/routes/"
cp -a "$AURORA_ROOT/src/components/layout/AppRoot.tsx" "$OUTPUT_DIR/src/components/layout/"
cp -a "$AURORA_ROOT/src/services/analytics.ts" "$OUTPUT_DIR/src/services/"
cp -a "$AURORA_ROOT/src/services/oneDrivePickerService.ts" "$OUTPUT_DIR/src/services/"
cp -a "$AURORA_ROOT/src/services/googleDrivePickerService.ts" "$OUTPUT_DIR/src/services/"
cat > "$OUTPUT_DIR/src/hooks/usePosthogTracking.ts" <<'EOF'
export function usePosthogTracking(): void {
  // No-op: client-only Aurora build without PostHog
}
EOF
# Stubs client-side apenas quando o arquivo não existir no upstream
for stub in \
  src/services/hardwareSigningService.ts \
  src/utils/automationExecutor.ts \
  src/tools/formFill/formApi.ts \
  src/tools/SharedSign.tsx; do
  if [[ ! -f "$OUTPUT_DIR/$stub" && -f "$AURORA_ROOT/$stub" ]]; then
    mkdir -p "$OUTPUT_DIR/$(dirname "$stub")"
    cp -a "$AURORA_ROOT/$stub" "$OUTPUT_DIR/$stub"
  fi
done

echo "==> 6. Ajustando aliases (@app/* e @editor/*) e package.json..."
node -e '
const fs = require("node:fs");

// tsconfig.json: gera limpo suportando tanto @app/* (hooks Aurora) quanto @editor/* (upstream novo)
const ts = {
  compilerOptions: {
    target: "es2022",
    jsx: "react-jsx",
    module: "esnext",
    moduleResolution: "bundler",
    paths: {
      "@app/*": ["./src/*"],
      "@editor/*": ["./src/*"],
    },
    resolveJsonModule: true,
    esModuleInterop: true,
    forceConsistentCasingInFileNames: true,
    strict: true,
    skipLibCheck: true,
  },
  include: ["src", "src/global.d.ts", "vite-env.d.ts", "vite.config.ts"],
  exclude: ["src/**/*.stories.*"],
};
fs.writeFileSync("tsconfig.json", JSON.stringify(ts, null, 2) + "\n");

// vite.config.ts: adiciona alias @editor apontando para ./src
let viteCfg = fs.readFileSync("vite.config.ts", "utf8");
if (!viteCfg.includes("\"@editor\"")) {
  viteCfg = viteCfg.replace(
    "\"@app\": path.resolve(__dirname, \"src\"),",
    "\"@app\": path.resolve(__dirname, \"src\"),\n        \"@editor\": path.resolve(__dirname, \"src\"),"
  );
  fs.writeFileSync("vite.config.ts", viteCfg);
}

// package.json: mantém as deps atualizadas do upstream (ex.: lucide-static) e remove o que não usamos
const pkg = JSON.parse(fs.readFileSync("package.json", "utf8"));
pkg.name = "aurora";
pkg.license = "MIT";
delete pkg.proxy;
delete pkg.depcheck;
delete pkg.msw;
pkg.engines = { node: ">=22.0.0" };

const dropDeps = [
  "@azure/msal-browser", "@posthog/react", "posthog-js", "@stripe/react-stripe-js", "@stripe/stripe-js",
  "@supabase/supabase-js", "@tauri-apps/api", "@tauri-apps/plugin-dialog",
  "@tauri-apps/plugin-fs", "@tauri-apps/plugin-http", "@tauri-apps/plugin-notification",
  "@tauri-apps/plugin-shell", "@userback/widget", "d3", "license-report", "peerjs", "react-easy-crop",
  "recharts", "web-vitals"
];
const dropDevDeps = [
  "@mswjs/interceptors", "@storybook/addon-a11y", "@storybook/addon-docs", "@storybook/addon-themes",
  "@storybook/addon-vitest", "@storybook/react-vite", "storybook", "@tauri-apps/cli",
  "@testing-library/user-event", "@types/d3", "@types/gapi", "@types/gapi.client.drive-v3",
  "@types/google.accounts", "@types/google.picker", "@typescript-eslint/eslint-plugin",
  "@typescript-eslint/parser", "@typescript/native", "@vitest/browser", "dotenv", "dpdm",
  "json-schema-to-typescript", "license-checker", "msw", "msw-storybook-addon", "oxfmt",
  "postcss-cli", "postcss-preset-mantine", "postcss-simple-vars", "puppeteer", "stylelint",
  "vite-plugin-compression2", "vite-tsconfig-paths"
];

for (const d of dropDeps) delete pkg.dependencies?.[d];
for (const d of dropDevDeps) delete pkg.devDependencies?.[d];

pkg.scripts = {
  dev: "vite",
  build: "node scripts/fetch-wasm.mjs && vite build",
  preview: "vite preview",
  typecheck: "tsc --noEmit",
  lint: "oxlint",
  test: "vitest run",
  "wasm:build": "cd pdfcpu-wasm && GOOS=js GOARCH=wasm go build -trimpath -ldflags=\"-s -w\" -o pdfcpu.wasm ./cmd/wasm && cp \"$(go env GOROOT)/lib/wasm/wasm_exec.js\" ./wasm_exec.js",
  "wasm:fetch": "node scripts/fetch-wasm.mjs"
};

fs.writeFileSync("package.json", JSON.stringify(pkg, null, 2) + "\n");
'

echo "==> 7. Aplicando bypass-tool.ts nos hooks ainda não portados para WASM..."
if command -v npx >/dev/null 2>&1; then
  npx --yes tsx scripts/bypass-tool.ts || true
fi

# Garante que hooks antigos/bypass apontem para @app/hooks/tools/shared/toolOperationTypes
find src/hooks/tools -name "*.ts" -exec sed -i 's|@app/tools/shared/toolOperationTypes|@app/hooks/tools/shared/toolOperationTypes|g' {} +

# Ajusta imports relativos profundos para assets/ após achatamento de src/editor/core -> src/
find src -type f \( -name "*.ts" -o -name "*.tsx" \) -exec sed -i -E 's|(\.\./)+assets/3rdPartyLicenses\.json|@app/assets/3rdPartyLicenses.json|g' {} +

if [[ "$RUN_BUILD" == "true" ]]; then
  echo "==> 8. Instalando dependências e testando build (VERCEL=1 npm run build)..."
  npm install
  VERCEL=1 npm run build
fi

echo "==> Concluído! Resultado em: ${OUTPUT_DIR}"
