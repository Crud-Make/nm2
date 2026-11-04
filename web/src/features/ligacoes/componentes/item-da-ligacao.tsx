import { useState } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";

import { caminhoDoAudio, useApagarLigacao, useGerarDeNovo, type Ligacao } from "../api/ligacoes";
import { duracao, quando } from "../regras";
import { DetalheDaLigacao } from "./detalhe-da-ligacao";

interface Props {
  ligacao: Ligacao;
  podeApagar: boolean;
}

const ESTADO: Record<Ligacao["estado"], string | undefined> = {
  ouvindo: "Ouvindo…",
  nao_gravada: "Não gravada",
  falhou: "Não ficou pronto",
  pronto: undefined,
};

export function ItemDaLigacao({ ligacao, podeApagar }: Props) {
  const [aberto, setAberto] = useState(false);
  const [ouvindo, setOuvindo] = useState(false);
  const pronta = ligacao.estado === "pronto";
  const detalhes = [
    quando(ligacao.criadoEm),
    ligacao.duracaoSegundos ? duracao(ligacao.duracaoSegundos) : undefined,
    ligacao.enviadoPor,
  ].filter(Boolean);

  return (
    <li className="space-y-2 rounded-md border px-3 py-2">
      <button
        type="button"
        aria-expanded={pronta ? aberto : undefined}
        disabled={!pronta}
        onClick={() => setAberto((v) => !v)}
        className="w-full text-left disabled:cursor-default"
      >
        <p className="truncate text-sm">{ligacao.resumo ?? "Ligação"}</p>
        <p className="text-xs text-muted-foreground tabular-nums">{detalhes.join(" · ")}</p>
      </button>
      <Situacao ligacao={ligacao} />
      {aberto && <DetalheDaLigacao id={ligacao.id} />}
      {ouvindo && (
        <audio controls autoPlay src={caminhoDoAudio(ligacao.id)} className="h-9 w-full" />
      )}
      <Acoes
        ligacao={ligacao}
        podeApagar={podeApagar}
        ouvindo={ouvindo}
        aoOuvir={() => setOuvindo(true)}
      />
    </li>
  );
}

function Situacao({ ligacao }: { ligacao: Ligacao }) {
  const estado = ESTADO[ligacao.estado];
  if (estado === undefined) return null;
  return (
    <p className="text-xs">
      <span className={ligacao.estado === "falhou" ? "text-atencao" : "text-texto-2"}>
        {estado}
      </span>
      {ligacao.motivo && <span className="text-muted-foreground"> · {ligacao.motivo}</span>}
    </p>
  );
}

interface PropsDasAcoes extends Props {
  ouvindo: boolean;
  aoOuvir: () => void;
}

function Acoes({ ligacao, podeApagar, ouvindo, aoOuvir }: PropsDasAcoes) {
  const gerar = useGerarDeNovo();
  const apagar = useApagarLigacao();
  const pronta = ligacao.estado === "pronto";
  return (
    <>
      <div className="flex flex-wrap gap-1.5">
        {ligacao.estado !== "nao_gravada" && !ouvindo && (
          <Button variante="contorno" className="h-7 px-2 text-xs" onClick={aoOuvir}>
            Ouvir a gravação
          </Button>
        )}
        {(ligacao.estado === "falhou" || pronta) && (
          <Button
            variante="contorno"
            className="h-7 px-2 text-xs"
            disabled={gerar.isPending}
            onClick={() => gerar.mutate(ligacao.id)}
          >
            Gerar de novo
          </Button>
        )}
        {podeApagar && (
          <Button
            variante="fantasma"
            className="h-7 px-2 text-xs"
            disabled={apagar.isPending}
            onClick={() => apagar.mutate(ligacao.id)}
          >
            Apagar
          </Button>
        )}
      </div>
      <ErroDaAcao erro={gerar.error ?? apagar.error} />
    </>
  );
}

function ErroDaAcao({ erro }: { erro: Error | null }) {
  if (erro === null) return null;
  return (
    <p role="alert" className="text-xs text-destructive">
      {mensagemDoErro(erro)}
    </p>
  );
}

function mensagemDoErro(erro: unknown): string {
  if (ehStatus(erro, 409)) return "Esta ligação já está sendo ouvida.";
  if (ehStatus(erro, 403)) return "Só quem enviou o áudio ou o administrador pode apagar.";
  return "Não foi possível concluir. Tente de novo.";
}
