import { Button } from "@/ui/button";

import { usePararCronometro, useCronometro, type Cronometro } from "../../api/tempo";
import { formatarCorrendo, segundosDesde } from "../../tempo";
import { ErroPerto, mensagemDoErro } from "../erro-perto";
import { useAgora } from "./use-agora";

interface Props {
  aoAbrirTarefa: (id: string) => void;
}

// topo do ClickNM: só aparece com um cronômetro meu correndo (055-G, item 47)
export function FaixaDoCronometro({ aoAbrirTarefa }: Props) {
  const cronometro = useCronometro();
  if (cronometro.isError) {
    return <ErroPerto texto="Não foi possível ver o cronômetro. Recarregue a página." />;
  }
  if (cronometro.data == null) return null;
  return <Faixa ativo={cronometro.data} aoAbrirTarefa={aoAbrirTarefa} />;
}

function Faixa({ ativo, aoAbrirTarefa }: Props & { ativo: Cronometro }) {
  const agora = useAgora();
  const parar = usePararCronometro();
  return (
    <div
      role="status"
      aria-label="Cronômetro ativo"
      className="flex items-center gap-3 border-b border-l-2 border-l-canal-acento bg-card px-4 py-2 text-[13px]"
    >
      <span className="text-muted-foreground">Cronômetro em</span>
      <button
        type="button"
        onClick={() => aoAbrirTarefa(ativo.tarefa.id)}
        className="min-w-0 truncate font-medium hover:underline"
      >
        {ativo.tarefa.descricao}
      </button>
      <span className="font-medium tabular-nums">
        {formatarCorrendo(segundosDesde(ativo.inicio, agora))}
      </span>
      <Button
        variante="contorno"
        className="ml-auto h-7 px-3 text-xs"
        disabled={parar.isPending}
        onClick={() => parar.mutate()}
      >
        Parar cronômetro
      </Button>
      <ErroPerto texto={mensagemDoErro(parar.error)} />
    </div>
  );
}
