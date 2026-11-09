import { Button } from "@/ui/button";

import { useVotar, type CampoEmVigor } from "../../api/campos-valores";
import { useEu } from "../../api/comentarios";
import { ErroPerto, mensagemDoErro } from "../erro-perto";
import { BarraDeProgresso } from "./editores-de-numero";
import { comoIds, comoNumero } from "./valores";

const RESULTADO = new Intl.NumberFormat("pt-BR", { maximumFractionDigits: 2 });

// fórmula e progresso automático vêm prontos do servidor: só leitura
export function Calculado({ campo, valor }: { campo: CampoEmVigor; valor: unknown }) {
  const n = comoNumero(valor);
  if (campo.tipo === "progresso" && n !== undefined) return <BarraDeProgresso valor={n} />;
  return (
    <span aria-label={campo.nome} className="block pt-1.5 text-[13px] tabular-nums">
      {n === undefined ? "—" : RESULTADO.format(n)}
    </span>
  );
}

interface VotacaoProps {
  tarefaId: string;
  campo: CampoEmVigor;
  valor: unknown;
}

const textoDosVotos = (n: number) => (n === 1 ? "1 voto" : `${n} votos`);

export function Votacao({ tarefaId, campo, valor }: VotacaoProps) {
  const eu = useEu();
  const votar = useVotar(tarefaId, campo.id);
  const votos = comoIds(valor);
  const votei = eu.data !== undefined && votos.includes(eu.data.id);
  return (
    <div className="flex flex-col gap-1">
      <div className="flex min-h-8 items-center gap-3 text-[13px]">
        <span className="tabular-nums">{textoDosVotos(votos.length)}</span>
        <Button
          variante="contorno"
          className="h-7 px-3 text-xs"
          disabled={eu.data === undefined || votar.isPending}
          onClick={() => votar.mutate(!votei)}
        >
          {votei ? "Tirar voto" : "Votar"}
        </Button>
      </div>
      <ErroPerto texto={mensagemDoErro(votar.error)} />
    </div>
  );
}
