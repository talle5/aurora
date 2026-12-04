# Aurora

Editor e suíte de ferramentas PDF **100% client-side**, construído sobre a interface do [Stirling-PDF](https://github.com/Stirling-Tools/Stirling-PDF) (baseada na versão **`v3.5.0`**). O processamento dos documentos roda localmente no navegador via **WebAssembly (Go + `pdfcpu`)**.

---

## Visão Geral

O **Aurora** elimina a dependência do backend Java/Spring do Stirling-PDF, movendo o processamento para o cliente através de um módulo Go compilado para WebAssembly (`pdfcpu.wasm`), integrado ao frontend React por uma camada de comunicação binária em [`src/brain/`](src/brain/).

### Principais características

- **Processamento local via WebAssembly**: manipulação de PDFs diretamente no navegador com `pdfcpu` compilado em Go WASM — nenhum arquivo é enviado para servidores.
- **Interface do upstream `v3.5.0`**: viewer com régua, SuperSearch, editor de texto (`pdfTextEditor`), assinatura, anotações, redação e miniaturas, via `@embedpdf/*`, `pdfjs-dist` e `@cantoo/pdf-lib`.
- **Sem nuvem nem telemetria**: OneDrive, Google Drive, PostHog e documentação da API REST foram removidos/stubbados.

---

## Ferramentas Disponíveis via WASM (`pdfcpu`)

As operações são expostas dinamicamente pelo manifesto do módulo Go (`pdfcpuGetManifest`) em [`src/brain/wasm.ts`](src/brain/wasm.ts) e consumidas pelos hooks em `src/hooks/tools/`:

| Operação | Método no Engine | Hook de Operação |
| --- | --- | --- |
| Unir PDFs | `merge` | `useMergeOperation` |
| Girar páginas | `rotate` | `useRotateOperation` |
| Comprimir / Otimizar | `optimize` | `useCompressOperation` |
| Recortar páginas | `crop` | `useCropOperation` |
| Ajustar escala de página | `zoom` | `useAdjustPageScaleOperation` |
| Página única grande | `singlePage` | `useSingleLargePageOperation` |
| Imposição de livreto | `booklet` | `useBookletImpositionOperation` |
| Adicionar marca d'água | `addWaterMark` | `useAddWatermarkOperation` |
| Proteger com senha | `encrypt` | `useAddPasswordOperation` |
| Remover senha | `removePassword` | `useRemovePasswordOperation` |
| Desbloquear formulários | `unlockForm` | `useUnlockPdfFormsOperation` |
| Remover páginas | `removePages` | `useRemovePagesOperation` |
| Extrair imagens | `extractImages` | `useExtractImagesOperation` |
| Informações do PDF | `getInfo` | `useGetPdfInfoOperation` |
| Validar assinaturas | `validateSignatures` | `useValidateSignatureOperation` |
| Remover assinatura de certificado | `removeSignatures` | `useRemoveCertificateSignOperation` |

> Ferramentas do upstream ainda não portadas para WASM usam um *bypass* gerado por [`scripts/bypass-tool.ts`](scripts/bypass-tool.ts), que devolve o arquivo sem alteração em vez de chamar `/api/v1/*`.

---

## Progresso das Operações (TODO)

Acompanhamento do porte das **51 operações** do upstream para execução 100% local (**20/51 concluídas**):

- [x] **Unir PDFs** — `merge` (`useMergeOperation`)
- [x] **Girar páginas** — `rotate` (`useRotateOperation`)
- [x] **Comprimir / Otimizar** — `optimize` (`useCompressOperation`)
- [x] **Recortar páginas** — `crop` (`useCropOperation`)
- [x] **Ajustar escala / tamanho de página** — `zoom` (`useAdjustPageScaleOperation`)
- [x] **Página única grande** — `singlePage` (`useSingleLargePageOperation`)
- [x] **Imposição de livreto** — `booklet` (`useBookletImpositionOperation`)
- [x] **Adicionar marca d'água** — `addWaterMark` (`useAddWatermarkOperation`)
- [x] **Proteger com senha** — `encrypt` (`useAddPasswordOperation`)
- [x] **Remover senha** — `removePassword` (`useRemovePasswordOperation`)
- [x] **Desbloquear formulários** — `unlockForm` (`useUnlockPdfFormsOperation`)
- [x] **Remover páginas** — `removePages` (`useRemovePagesOperation`)
- [x] **Extrair imagens** — `extractImages` (`useExtractImagesOperation`)
- [x] **Informações do PDF** — `getInfo` (`useGetPdfInfoOperation`)
- [x] **Validar assinaturas** — `validateSignatures` (`useValidateSignatureOperation`)
- [x] **Remover assinatura de certificado** — `removeSignatures` (`useRemoveCertificateSignOperation`)
- [x] **Ajustar cores / contraste** (`useAdjustContrastOperation` — Canvas + PDFium WASM)
- [x] **Remover anotações** (`useRemoveAnnotationsOperation` — PDFium WASM)
- [x] **Comparar PDFs** (`useCompareOperation` — Web Workers + `pdfjs-dist`)
- [x] **Automatizar fluxos (Automate)** (`useAutomateOperation` — orquestração local das ferramentas)
- [ ] **Gerenciar anexos** (`useAddAttachmentsOperation`)
- [ ] **Renomear PDF automaticamente** (`useAutoRenameOperation`)
- [ ] **Assinar com certificado digital** (`useCertSignOperation`)
- [ ] **Alterar metadados** (`useChangeMetadataOperation`)
- [ ] **Alterar permissões** (`useChangePermissionsOperation`)
- [ ] **Criar portfólio PDF** (`useCreatePortfolioOperation`)
- [ ] **Editar sumário / marcadores** (`useEditTableOfContentsOperation`)
- [ ] **Achatar PDF / formulários** (`useFlattenOperation`)
- [ ] **Sobrepor PDFs** (`useOverlayPdfsOperation`)
- [ ] **Layout multipágina** (`usePageLayoutOperation`)
- [ ] **Redação automática** (`useRedactOperation`)
- [ ] **Remover páginas em branco** (`useRemoveBlanksOperation`)
- [ ] **Remover imagens** (`useRemoveImageOperation`)
- [ ] **Reorganizar páginas** (`useReorganizePagesOperation`)
- [ ] **Reparar PDF** (`useRepairOperation`)
- [ ] **Substituir / inverter cores** (`useReplaceColorOperation`)
- [ ] **Sanitizar PDF** (`useSanitizeOperation`)
- [ ] **Detectar e dividir fotos escaneadas** (`useScannerImageSplitOperation`)
- [ ] **Assinar PDF (hook de operação / automação)** (`useSignOperation` — *a assinatura interativa no viewer já funciona client-side*)
- [ ] **Dividir PDF** (`useSplitOperation`)
- [ ] **Carimbo de tempo RFC 3161** (`useTimestampPdfOperation`)
- [ ] **Adicionar números de página** (`useAddPageNumbersOperation`)
- [ ] **Adicionar carimbo** (`useAddStampOperation`)
- [ ] **Detecção automática de formulários (IA)** (`useAutoFormDetectionOperation`)
- [ ] **Rotação automática** (`useAutoRotateOperation` — *análise usa API; rotação usa PDFium*)
- [ ] **Verificar acessibilidade (PDF/UA)** (`useCheckAccessibilityOperation`)
- [ ] **Classificar documento (pipeline)** (`useClassifyOperation`)
- [ ] **Converter de/para PDF** (`useConvertOperation`)
- [ ] **Extrair páginas** (`useExtractPagesOperation`)
- [ ] **OCR (Reconhecimento de texto)** (`useOCROperation`)
- [ ] **Exibir JavaScript embutido** (`useShowJSOperation`)

---

## Stack

- **Frontend**: React 19, TypeScript, Vite 7, React Router 7, TanStack Query/Table/Virtual
- **UI & Estilo**: Mantine 8, Tailwind CSS 4, `lucide-static` (via `vite-plugin-svgr`)
- **PDF & WASM**: Go WebAssembly (`pdfcpu-wasm`), `@embedpdf/*` (PDFium), `@cantoo/pdf-lib`, `pdfjs-dist`
- **Internacionalização**: `i18next` / `react-i18next` (traduções em TOML)
- **Qualidade & Testes**: Oxlint (type-aware), Vitest, Testing Library, Playwright
---

## Primeiros Passos

### Pré-requisitos

- **Node.js ≥ 22** e **npm**
- **Go** *(opcional, apenas para recompilar o `pdfcpu-wasm`)*

### Instalação e desenvolvimento

```bash
git clone https://github.com/talle5/aurora.git
cd aurora
npm install
npm run wasm:fetch   # baixa pdfcpu.wasm + wasm_exec.js da Release wasm-latest
npm run dev          # http://localhost:5173
```

Para recompilar o WASM localmente (requer Go):

```bash
npm run wasm:build
```

### Build de produção

```bash
npm run build        # fetch-wasm + vite build
npm run preview
```

O build gera `dist/` com `wasm/pdfcpu.wasm`, `wasm/wasm_exec.js` e `pdfium/pdfium.wasm`.

---

## Deploy na Vercel

Experimente sem intalar nada.

---

## Release do WebAssembly

O workflow [`.github/workflows/release-wasm.yml`](.github/workflows/release-wasm.yml) compila o módulo Go e publica `pdfcpu.wasm`, `pdfcpu.wasm.gz`, `pdfcpu.wasm.br`, `wasm_exec.js`, `manifest.json` e `SHA256SUMS.txt` nas **GitHub Releases**:

- **Versionada**: `git tag wasm-v1.0.0 && git push origin wasm-v1.0.0`
- **Contínua (`wasm-latest`)**: automática em pushes para `main` que alteram `pdfcpu-wasm/**` (ou via **Actions → Run workflow**).

Para servir o WASM de uma CDN externa:

```bash
VITE_WASM_BASE_URL=https://sua-cdn.exemplo.com/wasm/wasm-v1.0.0
```

> **CORS**: downloads diretos de GitHub Releases não enviam `Access-Control-Allow-Origin`. Para usá-los direto no navegador, coloque um proxy com CORS na frente (ex.: Cloudflare Worker) ou espelhe em GitHub Pages / R2.

---

## Sincronizando com o Upstream

O script [`scripts/sync-upstream.sh`](scripts/sync-upstream.sh) baixa uma tag do Stirling-PDF, remove as camadas proprietárias/SaaS/desktop, achata `frontend/src/editor/core/` → `src/` e reaplica o overlay do Aurora (WASM, hooks, stubs, configs):

```bash
bash scripts/sync-upstream.sh /tmp/aurora-novo v3.5.0
```

Recomenda-se aplicar o resultado em uma branch separada e validar com `npm run lint` e `VERCEL=1 npm run build` antes do merge.

---

## Testes e Qualidade

```bash
npm run typecheck    # tsc --noEmit
npm run lint         # oxlint (type-aware)
npm test             # vitest
npx playwright test  # E2E
```

---

## Documentação Adicional

- [`docs/DeveloperGuide.md`](docs/DeveloperGuide.md) — convenções de arquitetura do frontend e aliases.

---

## Licença

Consulte os arquivos [`LICENCE`](LICENCE) e [`NOTICE`](NOTICE).
