import { cn } from "cn";
import { useState } from "react";

import { Button } from "@/ui/button";

import {
  useAnexarCalculo,
  useBaixarArquivoDoCalculo,
  type FormatoDoArquivo,
} from "../../api/arquivos-do-calculo";
import type { Calculo } from "../../api/planilha";
import { BOTAO_PRIMARIO } from "./visual";

const FORMATOS: { formato: FormatoDoArquivo; rotulo: string }[] = [
  { formato: "pdf", rotulo: "PDF" },
  { formato: "docx", rotulo: "Word" },
  { formato: "xlsx", rotulo: "Excel" },
];

type Props = { calculo: Calculo; aoRefazer: () => void };

// os arquivos saem do cálculo gravado, sem recalcular (spec 094, cenário 35); ficam na faixa do topo
export function AcoesDoCalculo({ calculo, aoRefazer }: Props) {
  const baixar = useBaixarArquivoDoCalculo();
  return (
    <div className="space-y-1.5 @3xl:max-w-[26rem] @3xl:text-right">
      <div className="flex flex-wrap gap-2 @3xl:justify-end">
        {FORMATOS.map(({ formato, rotulo }) => (
          <Button
            key={formato}
            variante="contorno"
            className="h-8 px-3"
            disabled={baixar.isPending}
            onClick={() => baixar.mutate({ id: calculo.id, formato })}
          >
            {baixar.isPending && baixar.variables.formato === formato
              ? "Gerando..."
              : `Baixar ${rotulo}`}
          </Button>
        ))}
        <Button variante="fantasma" className="h-8 px-3" onClick={aoRefazer}>
          Refazer
        </Button>
      </div>
      {baixar.error !== null && (
        <p role="alert" className="text-xs text-destructive">
          {baixar.error.message}
        </p>
      )}
    </div>
  );
}

// no pé do resultado: anexar à pasta do cliente, ou por que não dá
export function AnexoDoCalculo({ calculo }: { calculo: Calculo }) {
  const ligado = calculo.processoId !== null || calculo.clienteId !== null;
  if (ligado) return <AnexarAoProcesso id={calculo.id} />;
  return (
    <p className="text-xs text-muted-foreground">
      Sem processo nem cliente: para anexar, refaça escolhendo o processo.
    </p>
  );
}

function AnexarAoProcesso({ id }: { id: string }) {
  const anexar = useAnexarCalculo();
  const [formato, setFormato] = useState<FormatoDoArquivo>("pdf");
  // a mesma chave na nova tentativa do mesmo arquivo: o servidor não duplica o anexo
  const [chaves, setChaves] = useState<Partial<Record<FormatoDoArquivo, string>>>({});

  function enviar() {
    const chave = chaves[formato] ?? crypto.randomUUID();
    setChaves((c) => ({ ...c, [formato]: chave }));
    anexar.mutate({ id, formato, chave });
  }

  return (
    <div className="space-y-1.5">
      <div className="flex flex-wrap items-center gap-2">
        <SeletorDeFormato formato={formato} aoMudar={setFormato} />
        <Button className={`h-8 ${BOTAO_PRIMARIO}`} disabled={anexar.isPending} onClick={enviar}>
          {anexar.isPending ? "Anexando..." : "Anexar ao processo"}
        </Button>
      </div>
      {anexar.data !== undefined && (
        <p role="status" className="text-xs">
          Anexado à pasta do cliente como <span className="font-medium">{anexar.data.nome}</span>
        </p>
      )}
      {anexar.error !== null && (
        <p role="alert" className="text-xs text-destructive">
          {anexar.error.message}
        </p>
      )}
    </div>
  );
}

type PropsDoFormato = {
  formato: FormatoDoArquivo;
  aoMudar: (f: FormatoDoArquivo) => void;
};

function SeletorDeFormato({ formato, aoMudar }: PropsDoFormato) {
  return (
    <select
      aria-label="Formato do anexo"
      value={formato}
      onChange={(e) =>
        aoMudar(FORMATOS.find((f) => f.formato === e.target.value)?.formato ?? "pdf")
      }
      className="h-8 rounded-lg border border-input bg-card px-2 text-sm"
    >
      {FORMATOS.map((f) => (
        <option key={f.formato} value={f.formato}>
          {f.rotulo}
        </option>
      ))}
    </select>
  );
}

type PropsDaColuna = { calculo: Calculo; aoVerMemoria: () => void };

// rótulo longo quebra em duas linhas na coluna estreita, sem cortar o texto
const SECUNDARIO =
  "h-auto min-h-8 w-full min-w-0 px-2 py-1.5 text-[13px] leading-tight whitespace-normal";

/*
 * Rodapé da coluna "Resumo e prévia do PDF": "Baixar PDF" na largura toda e, em grade 2×2, Word,
 * Excel, anexar o PDF à pasta do cliente e a memória completa (que mantém o anexo em outro formato).
 */
export function AcoesDaColuna({ calculo, aoVerMemoria }: PropsDaColuna) {
  const baixar = useBaixarArquivoDoCalculo();
  const botao = (formato: FormatoDoArquivo) => ({ baixar, id: calculo.id, formato });
  return (
    <div className="@container space-y-2">
      <BotaoBaixar {...botao("pdf")} />
      <div className="grid grid-cols-2 gap-2">
        <BotaoBaixar {...botao("docx")} />
        <BotaoBaixar {...botao("xlsx")} />
        <AnexarPdf calculo={calculo} />
        <Button variante="contorno" className={SECUNDARIO} onClick={aoVerMemoria}>
          <Icone nome="memoria" className={NA_GRADE} />
          <span className="text-center">Ver memória completa</span>
        </Button>
      </div>
      {baixar.error !== null && (
        <p role="alert" className="text-xs text-destructive">
          {baixar.error.message}
        </p>
      )}
    </div>
  );
}

type PropsDoBotao = {
  baixar: ReturnType<typeof useBaixarArquivoDoCalculo>;
  id: string;
  formato: FormatoDoArquivo;
};

// o PDF é o primário na largura toda; Word e Excel ficam na grade
function BotaoBaixar({ baixar, id, formato }: PropsDoBotao) {
  const pdf = formato === "pdf";
  const nome = FORMATOS.find((f) => f.formato === formato)?.rotulo ?? formato;
  const gerando = baixar.isPending && baixar.variables.formato === formato;
  return (
    <Button
      variante={pdf ? "padrao" : "contorno"}
      className={pdf ? `w-full ${BOTAO_PRIMARIO}` : SECUNDARIO}
      disabled={baixar.isPending}
      onClick={() => baixar.mutate({ id, formato })}
    >
      <Icone nome="baixar" className={pdf ? undefined : NA_GRADE} />
      <span className="text-center">{gerando ? "Gerando..." : `Baixar ${nome}`}</span>
    </Button>
  );
}

const SEM_VINCULO = "Sem processo nem cliente: para anexar, refaça escolhendo o processo.";

// anexa o PDF; sem processo nem cliente fica desabilitado e o motivo aparece no título e na nota
function AnexarPdf({ calculo }: { calculo: Calculo }) {
  const ligado = calculo.processoId !== null || calculo.clienteId !== null;
  const anexar = useAnexarCalculo();
  // a mesma chave na nova tentativa: o servidor não duplica o anexo
  const [chave] = useState(() => crypto.randomUUID());
  return (
    <>
      <Button
        variante="contorno"
        className={SECUNDARIO}
        disabled={!ligado || anexar.isPending}
        title={ligado ? undefined : SEM_VINCULO}
        onClick={() => anexar.mutate({ id: calculo.id, formato: "pdf", chave })}
      >
        <Icone nome="anexar" className={NA_GRADE} />
        <span className="text-center">
          {anexar.isPending ? "Anexando..." : "Anexar à pasta do cliente"}
        </span>
      </Button>
      <p className="order-last col-span-2 text-xs empty:hidden">
        {!ligado && <span className="text-muted-foreground">{SEM_VINCULO}</span>}
        {anexar.data !== undefined && (
          <span role="status">
            Anexado à pasta do cliente como <span className="font-medium">{anexar.data.nome}</span>
          </span>
        )}
        {anexar.error !== null && (
          <span role="alert" className="text-destructive">
            {anexar.error.message}
          </span>
        )}
      </p>
    </>
  );
}

// na coluna estreita os ícones dos botões da grade saem para o rótulo caber
const NA_GRADE = "hidden @[20rem]:block";

const ICONES = {
  baixar: "M12 4v11m-4.5-4.5L12 15l4.5-4.5M5 19h14",
  anexar:
    "m20 11.5-7.8 7.8a5 5 0 0 1-7.1-7.1l8.5-8.5a3.3 3.3 0 0 1 4.7 4.7l-8.5 8.5a1.7 1.7 0 0 1-2.4-2.4l7.8-7.8",
  memoria:
    "M14 3H6.5A1.5 1.5 0 0 0 5 4.5v15A1.5 1.5 0 0 0 6.5 21h11a1.5 1.5 0 0 0 1.5-1.5V8zM14 3v5h5M8.5 13h7M8.5 17h7",
};

function Icone({ nome, className }: { nome: keyof typeof ICONES; className?: string }) {
  return (
    <svg
      aria-hidden
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth={1.75}
      strokeLinecap="round"
      strokeLinejoin="round"
      className={cn("size-4 shrink-0", className)}
    >
      <path d={ICONES[nome]} />
    </svg>
  );
}
