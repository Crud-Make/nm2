import { useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { Esqueleto } from "@/ui/estado";

/*
 * A prévia real do PDF: o mesmo arquivo do "Baixar PDF" (GET /v1/calculos/{id}/arquivo), gerado do
 * cálculo gravado; a 1ª página vira miniatura pelo pdfjs que o projeto já usa (chat, processos).
 * Clicar abre o PDF inteiro numa aba nova.
 */
class ErroDaPrevia extends Error {}

function motivo(status: number): string {
  if (status === 503)
    return "Prévia indisponível: o gerador de PDF está fora agora. O Word e o Excel saem normalmente.";
  if (status === 404) return "Este cálculo não foi encontrado para gerar a prévia.";
  if (status === 429) return "Muitos arquivos seguidos. A prévia volta em um minuto.";
  return "Não foi possível gerar a prévia do PDF agora.";
}

function usePdfDoCalculo(id: string) {
  return useQuery<Blob, ErroDaPrevia>({
    queryKey: ["calculos", "planilha", "pdf", id],
    // o cálculo gravado não muda: o PDF também não
    staleTime: Infinity,
    retry: false,
    queryFn: async () => {
      const { data, response } = await cliente.GET("/v1/calculos/{id}/arquivo", {
        params: { path: { id }, query: { formato: "pdf" } },
        parseAs: "blob",
      });
      if (!response.ok || data === undefined) throw new ErroDaPrevia(motivo(response.status));
      return data;
    },
  });
}

async function ehPdf(arquivo: Blob): Promise<boolean> {
  return (await arquivo.slice(0, 5).text()) === "%PDF-";
}

// o pdfjs é pesado: só baixa quando há um PDF de verdade; devolve a 1ª página como imagem
async function primeiraPagina(arquivo: Blob, largura: number): Promise<string | null> {
  if (!(await ehPdf(arquivo))) return null;
  const [pdfjs, worker] = await Promise.all([
    import("pdfjs-dist"),
    import("pdfjs-dist/build/pdf.worker.min.mjs?url"),
  ]);
  pdfjs.GlobalWorkerOptions.workerSrc = worker.default;
  const doc = await pdfjs.getDocument({ data: new Uint8Array(await arquivo.arrayBuffer()) })
    .promise;
  const pagina = await doc.getPage(1);
  const base = pagina.getViewport({ scale: 1 });
  const viewport = pagina.getViewport({ scale: (largura * 2) / base.width });
  const canvas = document.createElement("canvas");
  canvas.width = viewport.width;
  canvas.height = viewport.height;
  await pagina.render({ canvas, viewport }).promise;
  return canvas.toDataURL("image/png");
}

// a 1ª página em imagem; null quando o pdfjs não consegue desenhar (cai no link para o PDF)
function useMiniatura(id: string, arquivo: Blob | undefined) {
  return useQuery<string | null>({
    queryKey: ["calculos", "planilha", "pdf", id, "miniatura"],
    enabled: arquivo !== undefined,
    staleTime: Infinity,
    retry: false,
    queryFn: async () => {
      if (arquivo === undefined) return null;
      return primeiraPagina(arquivo, 260).catch(() => null);
    },
  });
}

// o PDF inteiro numa aba nova; o endereço temporário é liberado depois que a aba abre
function abrir(arquivo: Blob) {
  const url = URL.createObjectURL(arquivo);
  window.open(url, "_blank", "noopener");
  setTimeout(() => URL.revokeObjectURL(url), 60_000);
}

const MOLDURA = "relative min-h-[13rem] flex-1 rounded-md border bg-(--calc-gelo)";

export function PreviaDoPdf({ id }: { id: string }) {
  const pdf = usePdfDoCalculo(id);
  const miniatura = useMiniatura(id, pdf.data);
  if (pdf.isError) {
    return (
      <div className={`${MOLDURA} flex items-center justify-center p-6`}>
        <p role="status" className="max-w-[18rem] text-center text-[13px] text-texto-2">
          {pdf.error.message}
        </p>
      </div>
    );
  }
  if (pdf.isPending || miniatura.isPending) return <PaginaCarregando />;
  const arquivo = pdf.data;
  return (
    <div className={MOLDURA}>
      <button
        type="button"
        aria-label="Abrir o PDF numa aba nova"
        title="Abrir o PDF numa aba nova"
        onClick={() => abrir(arquivo)}
        className="absolute inset-3 flex cursor-zoom-in items-center justify-center rounded-sm focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
      >
        {typeof miniatura.data === "string" ? (
          <img
            src={miniatura.data}
            alt="Prévia da 1ª página do PDF"
            className="max-h-full max-w-full border border-border bg-white object-contain"
          />
        ) : (
          <span className="max-w-[18rem] text-center text-[13px] text-texto-2">
            A miniatura não abriu neste navegador. Clique para ver o PDF.
          </span>
        )}
      </button>
    </div>
  );
}

// esqueleto no formato da folha A4, no mesmo lugar da miniatura
export function PaginaCarregando() {
  return (
    <div role="status" aria-label="Gerando a prévia do PDF" className={MOLDURA}>
      <div className="absolute inset-3 flex items-center justify-center">
        <Esqueleto className="aspect-[210/297] h-full max-h-full max-w-full" />
      </div>
    </div>
  );
}
