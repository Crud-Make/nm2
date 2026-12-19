import { useEffect, useState } from "react";

import { tamanhoLegivel } from "../api/anexos";

// o pdfjs é pesado: só baixa quando aparece um PDF; devolve a 1ª página como imagem
async function primeiraPagina(fonte: string, largura: number): Promise<string> {
  const [pdfjs, worker] = await Promise.all([
    import("pdfjs-dist"),
    import("pdfjs-dist/build/pdf.worker.min.mjs?url"),
  ]);
  pdfjs.GlobalWorkerOptions.workerSrc = worker.default;
  const doc = await pdfjs.getDocument({ url: fonte, withCredentials: true }).promise;
  const pagina = await doc.getPage(1);
  const base = pagina.getViewport({ scale: 1 });
  const viewport = pagina.getViewport({ scale: (largura * 2) / base.width });
  const canvas = document.createElement("canvas");
  canvas.width = viewport.width;
  canvas.height = viewport.height;
  await pagina.render({ canvas, viewport }).promise;
  return canvas.toDataURL("image/png");
}

function usePrevia(fonte: string | undefined, pdf: boolean, largura: number) {
  const [previa, setPrevia] = useState<string>();
  useEffect(() => {
    if (!pdf || fonte === undefined) return;
    let vivo = true;
    primeiraPagina(fonte, largura).then(
      (p) => vivo && setPrevia(p),
      () => undefined, // sem prévia, fica o cartão
    );
    return () => {
      vivo = false;
    };
  }, [fonte, pdf, largura]);
  return previa;
}

// arquivo local vira URL temporária, liberada quando a miniatura sai da tela
function useUrlLocal(arquivo: File | undefined) {
  const [url, setUrl] = useState<string>();
  useEffect(() => {
    if (arquivo === undefined) return;
    const u = URL.createObjectURL(arquivo);
    setUrl(u);
    return () => URL.revokeObjectURL(u);
  }, [arquivo]);
  return url;
}

function extensao(nome: string) {
  const i = nome.lastIndexOf(".");
  return i > 0 ? nome.slice(i + 1, i + 5).toUpperCase() : "ARQ";
}

type Props = { nome: string; mime: string; tamanho: number; url: string };

// prévia do anexo na bolha: foto, 1ª página do PDF ou cartão com tipo, nome e tamanho
export function Miniatura(p: Props) {
  const imagem = p.mime.startsWith("image/");
  const pdf = p.mime === "application/pdf";
  const previa = usePrevia(p.url, pdf, 240);
  const foto = imagem ? p.url : previa;
  if (foto !== undefined) {
    return (
      <a
        href={p.url}
        target="_blank"
        rel="noreferrer"
        title={p.nome}
        className="block max-w-60 overflow-hidden rounded-lg border bg-background"
      >
        <img src={foto} alt={p.nome} loading="lazy" className="max-h-60 max-w-60 rounded-lg" />
      </a>
    );
  }
  return (
    <a
      href={p.url}
      download={p.nome}
      title={p.nome}
      className="flex w-60 items-center gap-2 rounded-lg border bg-background/60 px-2 py-1.5 text-foreground"
    >
      <span className="shrink-0 rounded bg-muted px-1 py-0.5 text-[10px] font-semibold">
        {pdf ? "PDF" : extensao(p.nome)}
      </span>
      <span className="min-w-0 flex-1 truncate text-xs font-medium">{p.nome}</span>
      <span className="shrink-0 text-[10px] text-muted-foreground tabular-nums">
        {tamanhoLegivel(p.tamanho)}
      </span>
    </a>
  );
}

// "Eliene_Briefin… .pdf": corta no meio para a extensão continuar visível
function nomeCurto(nome: string, max = 16) {
  if (nome.length <= max) return nome;
  const i = nome.lastIndexOf(".");
  const ext = i > 0 ? nome.slice(i) : "";
  return `${nome.slice(0, max - ext.length - 2)}… ${ext}`;
}

// anexo escolhido no composer, antes de enviar (modelo do ChatGPT pedido pelo Thiago)
export type Situacao = "enviando" | "erro";
type Cartao = { arquivo: File; situacao?: Situacao; aoRemover?: () => void; aoTentar?: () => void };

export function CartaoPendente(p: Cartao) {
  const url = useUrlLocal(p.arquivo);
  const imagem = p.arquivo.type.startsWith("image/");
  return (
    <div
      title={p.arquivo.name}
      className="relative h-[90px] w-[120px] shrink-0 overflow-hidden rounded-2xl bg-muted"
    >
      {imagem && url !== undefined ? (
        <img src={url} alt={p.arquivo.name} className="size-full object-cover" />
      ) : (
        <div className="flex size-full flex-col items-center justify-center gap-1.5 px-2">
          <span className="rounded-md bg-background px-1.5 py-1 text-xs font-semibold">
            {p.arquivo.type === "application/pdf" ? "PDF" : extensao(p.arquivo.name)}
          </span>
          <span className="w-full truncate text-center text-[11px]">
            {nomeCurto(p.arquivo.name)}
          </span>
        </div>
      )}
      {p.situacao === "enviando" && (
        <div
          role="status"
          aria-label={`Enviando ${p.arquivo.name}`}
          className="absolute inset-0 grid place-items-center bg-background/60"
        >
          <span className="size-5 animate-spin rounded-full border-2 border-foreground border-t-transparent" />
        </div>
      )}
      {p.situacao === "erro" && (
        <button
          type="button"
          onClick={p.aoTentar}
          aria-label={`Não foi enviado. Tentar de novo ${p.arquivo.name}`}
          className="absolute inset-x-0 bottom-0 bg-destructive px-1 py-0.5 text-[11px] text-white"
        >
          Falhou · tentar de novo
        </button>
      )}
      {p.aoRemover && p.situacao !== "enviando" && (
        <button
          type="button"
          aria-label={`Remover ${p.arquivo.name}`}
          onClick={p.aoRemover}
          className="absolute top-1.5 right-1.5 grid size-5 place-items-center rounded-full bg-foreground text-[11px] leading-none text-background hover:opacity-80"
        >
          ✕
        </button>
      )}
    </div>
  );
}

export function CartoesPendentes(p: {
  arquivos: File[];
  aoRemover?: (i: number) => void;
  situacao?: (i: number) => Situacao | undefined;
  aoTentar?: (i: number) => void;
}) {
  if (p.arquivos.length === 0) return null;
  return (
    <ul aria-label="Anexos" className="flex flex-wrap gap-2 px-2 pt-2">
      {p.arquivos.map((a, i) => (
        <li key={`${a.name}:${a.size}:${i}`}>
          <CartaoPendente
            arquivo={a}
            situacao={p.situacao?.(i)}
            aoRemover={p.aoRemover && (() => p.aoRemover?.(i))}
            aoTentar={p.aoTentar && (() => p.aoTentar?.(i))}
          />
        </li>
      ))}
    </ul>
  );
}
