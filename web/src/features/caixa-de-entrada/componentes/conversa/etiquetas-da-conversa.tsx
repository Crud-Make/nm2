import { useState, type KeyboardEvent } from "react";

import type { ConversaResumo } from "@/api/tipos";
import { Input } from "@/ui/input";

import { useDefinirEtiquetas } from "../../api/etiquetas";
import { useEtiquetasEmUso } from "../../api/filtros";
import {
  MAXIMO_DA_ETIQUETA,
  porEtiqueta,
  temEtiqueta,
  tirarEtiqueta,
} from "../../regras/etiquetas";
import { usePopover } from "../caixa-de-mensagem/use-popover";

const MAXIMO_DE_SUGESTOES = 8;

// pôr e tirar manda a lista inteira; enquanto salva, a tela já mostra a lista nova
export function EtiquetasDaConversa({
  conversa,
}: {
  conversa: ConversaResumo;
}) {
  const definir = useDefinirEtiquetas(conversa.id);
  const etiquetas = definir.isPending ? definir.variables : conversa.etiquetas;
  const salvar = (novas: string[]) => definir.mutate(novas);
  return (
    <div className="flex flex-wrap items-center gap-1.5 px-3 pb-2 md:px-5">
      <ul aria-label="Etiquetas da conversa" className="contents">
        {etiquetas.map((etiqueta) => (
          <li
            key={etiqueta}
            className="inline-flex h-6 items-center gap-0.5 rounded-full bg-canal-acento-suave pr-0.5 pl-2.5 text-xs font-medium text-canal-acento-texto"
          >
            {etiqueta}
            <button
              type="button"
              aria-label={`Tirar etiqueta ${etiqueta}`}
              disabled={definir.isPending}
              onClick={() => salvar(tirarEtiqueta(etiquetas, etiqueta))}
              className="grid size-5 place-items-center rounded hover:bg-pairar focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
            >
              <span aria-hidden>×</span>
            </button>
          </li>
        ))}
      </ul>
      <PorEtiqueta
        atuais={etiquetas}
        ocupado={definir.isPending}
        aoSalvar={salvar}
      />
      {definir.isError && (
        <p role="alert" className="text-xs text-destructive">
          Não foi possível salvar as etiquetas. Tente de novo.
        </p>
      )}
    </div>
  );
}

interface PorProps {
  atuais: string[];
  ocupado: boolean;
  aoSalvar: (etiquetas: string[]) => void;
}

function PorEtiqueta({ atuais, ocupado, aoSalvar }: PorProps) {
  const { aberto, area, alternar, fechar } = usePopover();
  const salvar = (etiquetas: string[]) => {
    fechar();
    if (etiquetas.length !== atuais.length) aoSalvar(etiquetas);
  };
  return (
    <div ref={area} className="relative">
      <button
        type="button"
        aria-expanded={aberto}
        disabled={ocupado}
        onClick={alternar}
        className="h-6 rounded-full px-2.5 text-xs font-medium text-muted-foreground ring-1 ring-border ring-inset hover:bg-pairar hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none disabled:opacity-60"
      >
        + Etiqueta
      </button>
      {aberto && <CampoDaEtiqueta atuais={atuais} aoSalvar={salvar} />}
    </div>
  );
}

function CampoDaEtiqueta({
  atuais,
  aoSalvar,
}: Pick<PorProps, "atuais" | "aoSalvar">) {
  const [texto, setTexto] = useState("");
  const [erro, setErro] = useState<string | undefined>(undefined);
  function por(valor: string) {
    const resultado = porEtiqueta(atuais, valor);
    if ("erro" in resultado) setErro(resultado.erro);
    else aoSalvar(resultado.etiquetas);
  }
  function aoTeclar(evento: KeyboardEvent<HTMLInputElement>) {
    if (evento.key !== "Enter") return;
    evento.preventDefault();
    por(texto);
  }
  return (
    <div className="absolute top-full left-0 z-20 mt-2 w-64 rounded-xl border bg-card p-2 shadow-flutuante">
      <Input
        autoFocus
        aria-label="Nova etiqueta"
        placeholder="Escreva e tecle Enter"
        className="h-9"
        maxLength={MAXIMO_DA_ETIQUETA * 2}
        aria-invalid={erro !== undefined}
        value={texto}
        onChange={(e) => {
          setTexto(e.target.value);
          setErro(undefined);
        }}
        onKeyDown={aoTeclar}
      />
      {erro !== undefined && (
        <p role="alert" className="mt-1.5 px-1 text-xs text-destructive">
          {erro}
        </p>
      )}
      <Sugestoes atuais={atuais} texto={texto} aoEscolher={por} />
    </div>
  );
}

interface SugestoesProps {
  atuais: string[];
  texto: string;
  aoEscolher: (etiqueta: string) => void;
}

// sugere as etiquetas já em uso no escritório, para a equipe não criar grafias diferentes
function Sugestoes({ atuais, texto, aoEscolher }: SugestoesProps) {
  const emUso = useEtiquetasEmUso();
  const busca = texto.trim().toLowerCase();
  const sugestoes = (emUso.data ?? [])
    .filter((e) => !temEtiqueta(atuais, e) && e.toLowerCase().includes(busca))
    .slice(0, MAXIMO_DE_SUGESTOES);
  if (sugestoes.length === 0) return null;
  return (
    <ul
      aria-label="Etiquetas em uso"
      className="mt-1.5 max-h-48 overflow-y-auto"
    >
      {sugestoes.map((etiqueta) => (
        <li key={etiqueta}>
          <button
            type="button"
            onClick={() => aoEscolher(etiqueta)}
            className="w-full truncate rounded-lg px-2.5 py-1.5 text-left text-[13px] hover:bg-pairar"
          >
            {etiqueta}
          </button>
        </li>
      ))}
    </ul>
  );
}
