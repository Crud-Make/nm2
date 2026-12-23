import { useId, useState } from "react";

import { MAXIMO_DO_COMANDO, MAXIMO_DO_TEXTO } from "../../api/preparo-ia";
import { lerPdf } from "./ler-pdf";

const CAMPO =
  "w-full rounded-md border border-input bg-card px-3 py-2 text-sm focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none";
const NUMERO = new Intl.NumberFormat("pt-BR");

function Contador({ atual, maximo }: { atual: number; maximo: number }) {
  return (
    <span className="text-[11px] text-muted-foreground tabular-nums">
      {NUMERO.format(atual)} / {NUMERO.format(maximo)}
    </span>
  );
}

function EscolherPdf({ aoLer }: { aoLer: (texto: string) => void }) {
  const [estado, setEstado] = useState<{ lendo: boolean; erro?: string }>({ lendo: false });
  const escolher = async (arquivo?: File) => {
    if (arquivo === undefined) return;
    setEstado({ lendo: true });
    const leitura = await lerPdf(arquivo);
    setEstado(leitura.ok ? { lendo: false } : { lendo: false, erro: leitura.motivo });
    if (leitura.ok) aoLer(leitura.texto);
  };
  return (
    <div className="flex flex-wrap items-center gap-2">
      <label className="inline-flex h-8 cursor-pointer items-center rounded-md border border-input bg-card px-3 text-xs font-medium hover:bg-pairar">
        {estado.lendo ? "Lendo o PDF…" : "Escolher PDF"}
        <input
          type="file"
          accept="application/pdf,.pdf"
          className="sr-only"
          aria-label="Escolher PDF do processo"
          onChange={(e) => void escolher(e.target.files?.[0])}
        />
      </label>
      {estado.erro !== undefined && (
        <p role="alert" className="text-xs text-destructive">
          {estado.erro}
        </p>
      )}
    </div>
  );
}

function AreaDeTexto(p: {
  id: string;
  rotulo: string;
  valor: string;
  maximo: number;
  linhas: number;
  exemplo: string;
  aoMudar: (valor: string) => void;
}) {
  return (
    <>
      <div className="flex items-center justify-between">
        <label htmlFor={p.id} className="text-sm font-medium">
          {p.rotulo}
        </label>
        <Contador atual={p.valor.length} maximo={p.maximo} />
      </div>
      <textarea
        id={p.id}
        rows={p.linhas}
        maxLength={p.maximo}
        value={p.valor}
        placeholder={p.exemplo}
        onChange={(e) => p.aoMudar(e.target.value)}
        className={CAMPO}
      />
    </>
  );
}

interface Props {
  texto: string;
  comando: string;
  aoMudarTexto: (texto: string) => void;
  aoMudarComando: (comando: string) => void;
}

// spec 079, cenário 5, e spec 080: anexar o processo para o Caco; colar o processo ou tirar o texto de um PDF, e dizer o que fazer com ele
export function CampoDoProcesso({ texto, comando, aoMudarTexto, aoMudarComando }: Props) {
  const id = useId();
  return (
    <div className="space-y-3">
      <div className="space-y-1.5">
        <AreaDeTexto
          id={`${id}-processo`}
          rotulo="Processo"
          valor={texto}
          maximo={MAXIMO_DO_TEXTO}
          linhas={4}
          exemplo="Cole aqui o texto do processo ou o trecho que importa"
          aoMudar={aoMudarTexto}
        />
        <EscolherPdf aoLer={(t) => aoMudarTexto(t.slice(0, MAXIMO_DO_TEXTO))} />
      </div>
      <div className="space-y-1.5">
        <AreaDeTexto
          id={`${id}-comando`}
          rotulo="O que o Caco deve fazer"
          valor={comando}
          maximo={MAXIMO_DO_COMANDO}
          linhas={2}
          exemplo="Opcional. Ex.: liste as contradições entre a inicial e a contestação"
          aoMudar={aoMudarComando}
        />
      </div>
    </div>
  );
}
