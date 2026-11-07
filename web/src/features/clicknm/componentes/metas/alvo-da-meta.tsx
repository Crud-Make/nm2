import { useState } from "react";

import { Button } from "@/ui/button";

import { useApagarAlvo } from "../../api/alvos-de-metas";
import type { AlvoDaMeta } from "../../api/metas";
import { formatarData } from "../../datas";
import {
  ROTULO_DO_TIPO_DO_ALVO,
  ehManual,
  erroDosCampos,
  formatarValor,
  resumoDoAlvo,
} from "../../metas";
import { ErroPerto } from "../erro-perto";
import { AtualizarAlvo } from "./atualizar-alvo";
import { FormularioDeAlvo } from "./formulario-de-alvo";
import { ApagarComConfirmacao, BOTAO_PEQUENO, BarraDeProgresso } from "./partes";

type Modo = "ver" | "atualizar" | "editar";

// um alvo da meta aberta: progresso, atualizar (manual), editar, apagar e o histórico
export function LinhaDoAlvo({ alvo }: { alvo: AlvoDaMeta }) {
  const [modo, setModo] = useState<Modo>("ver");
  const apagar = useApagarAlvo(alvo.id);
  if (modo === "editar") {
    return (
      <li className="py-3">
        <FormularioDeAlvo metaId={alvo.metaId} alvo={alvo} aoFechar={() => setModo("ver")} />
      </li>
    );
  }
  return (
    <li aria-label={alvo.nome} className="flex flex-col gap-2 py-3">
      <div className="flex flex-wrap items-baseline gap-2 text-[13px]">
        <span className="font-medium">{alvo.nome}</span>
        <span className="text-xs text-muted-foreground">{ROTULO_DO_TIPO_DO_ALVO[alvo.tipo]}</span>
        <span className="ml-auto text-texto-2 tabular-nums">{resumoDoAlvo(alvo)}</span>
      </div>
      <BarraDeProgresso progresso={alvo.progresso} rotulo={`Progresso de ${alvo.nome}`} />
      {modo === "atualizar" ? (
        <AtualizarAlvo alvo={alvo} aoFechar={() => setModo("ver")} />
      ) : (
        <AcoesDoAlvo alvo={alvo} apagar={apagar} aoModo={setModo} />
      )}
      <ErroPerto texto={erroDosCampos(apagar.error).texto} />
      <Historico alvo={alvo} />
    </li>
  );
}

function valorDaLinha(alvo: AlvoDaMeta, linha: NonNullable<AlvoDaMeta["historico"]>[number]) {
  if (linha.feito !== undefined) return linha.feito ? "Feito" : "Não feito";
  if (linha.atual !== undefined) return formatarValor(alvo.tipo, linha.atual, alvo.unidade);
  return "";
}

function Historico({ alvo }: { alvo: AlvoDaMeta }) {
  const linhas = alvo.historico ?? [];
  if (!ehManual(alvo.tipo)) return null;
  return (
    <details className="text-[13px]">
      <summary className="cursor-pointer text-xs text-texto-2">Histórico ({linhas.length})</summary>
      {linhas.length === 0 ? (
        <p className="py-1 text-muted-foreground">Nenhuma atualização ainda.</p>
      ) : (
        <ul aria-label={`Histórico de ${alvo.nome}`} className="mt-1 flex flex-col divide-y">
          {linhas.map((h) => (
            <li key={h.id} className="flex flex-wrap gap-x-3 py-1.5">
              <span className="text-texto-2 tabular-nums">{formatarData(h.criadoEm, true)}</span>
              <span>{h.usuario.nome}</span>
              <span className="ml-auto tabular-nums">{valorDaLinha(alvo, h)}</span>
              {h.nota !== undefined && <p className="w-full text-texto-2">{h.nota}</p>}
            </li>
          ))}
        </ul>
      )}
    </details>
  );
}

function AcoesDoAlvo(p: {
  alvo: AlvoDaMeta;
  apagar: ReturnType<typeof useApagarAlvo>;
  aoModo: (modo: Modo) => void;
}) {
  return (
    <div className="flex flex-wrap gap-1">
      {ehManual(p.alvo.tipo) && (
        <Button variante="contorno" className={BOTAO_PEQUENO} onClick={() => p.aoModo("atualizar")}>
          Atualizar
        </Button>
      )}
      <Button variante="fantasma" className={BOTAO_PEQUENO} onClick={() => p.aoModo("editar")}>
        Editar alvo
      </Button>
      <ApagarComConfirmacao
        rotulo="Apagar alvo"
        confirmar="Apagar alvo e histórico"
        pendente={p.apagar.isPending}
        aoApagar={() => p.apagar.mutate()}
      />
    </div>
  );
}
