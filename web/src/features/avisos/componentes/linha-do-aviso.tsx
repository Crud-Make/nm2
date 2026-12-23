import type { ReactNode } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";

import { useMudarStatusDoAviso, type Aviso } from "../api/avisos";
import { haQuanto, nomeDaGravidade, nomeDoTipo } from "../formatacao";

const corDaGravidade: Record<Aviso["gravidade"], string> = {
  critico: "bg-destructive/10 text-destructive",
  atencao: "bg-atencao-fundo text-atencao",
  informacao: "bg-muted text-muted-foreground",
};

interface Props {
  aviso: Aviso;
  aoAbrir: (rota: string) => void;
  extra?: ReactNode;
}

export function LinhaDoAviso({ aviso, aoAbrir, extra }: Props) {
  const mudar = useMudarStatusDoAviso();
  return (
    <li className="flex flex-col gap-1.5 py-2 md:flex-row md:items-center md:gap-4">
      <div className="min-w-0 flex-1 space-y-0.5">
        <div className="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
          <span className={`rounded px-1.5 py-px font-medium ${corDaGravidade[aviso.gravidade]}`}>
            {nomeDaGravidade[aviso.gravidade]}
          </span>
          <span>{nomeDoTipo[aviso.tipo]}</span>
          <span className="tabular-nums">{haQuanto(aviso.criadoEm)}</span>
        </div>
        <p className="text-sm font-medium">{aviso.titulo}</p>
        {aviso.corpo !== undefined && <p className="text-sm text-texto-2">{aviso.corpo}</p>}
        {extra}
        {mudar.isError && (
          <p role="alert" className="text-xs text-destructive">
            {ehStatus(mudar.error, 409)
              ? "Já existe um aviso igual aberto"
              : "Não foi possível mudar este aviso; tente de novo"}
          </p>
        )}
      </div>
      <Acoes aviso={aviso} aoAbrir={aoAbrir} mudar={mudar} />
    </li>
  );
}

function Acoes({
  aviso,
  aoAbrir,
  mudar,
}: Props & { mudar: ReturnType<typeof useMudarStatusDoAviso> }) {
  const aberto = aviso.status === "aberto";
  const { destino } = aviso;
  const rota = destino.semPermissao ? undefined : destino.rota;
  return (
    <div className="flex shrink-0 items-center gap-2">
      {destino.semPermissao && <span className="text-xs text-muted-foreground">sem permissão</span>}
      {/* sem rota e sem bloqueio: quem resolve é a plataforma, o rótulo já diz isso (spec 027, cenário 7) */}
      {!destino.semPermissao && rota === undefined && (
        <span className="text-xs text-muted-foreground">{destino.rotulo}</span>
      )}
      {rota !== undefined && (
        <Button variante="contorno" tamanho="compacto" onClick={() => aoAbrir(rota)}>
          {destino.rotulo}
        </Button>
      )}
      <Button
        variante="contorno"
        tamanho="compacto"
        disabled={mudar.isPending}
        onClick={() => mudar.mutate({ id: aviso.id, status: aberto ? "resolvido" : "aberto" })}
      >
        {aberto ? "Marcar resolvido" : "Reabrir"}
      </Button>
    </div>
  );
}
