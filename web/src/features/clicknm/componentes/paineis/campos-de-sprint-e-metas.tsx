import { useArvore } from "../../api/arvore";
import { useMetas } from "../../api/metas";
import type { CardPainel } from "../../api/paineis";
import { ehPastaDeSprints } from "../../sprints";
import { EscolhaMultipla } from "../escolha-multipla";
import { MAXIMO_DE_METAS } from "./cards";
import { Escolha } from "./escolha";

type De<T extends CardPainel["tipo"]> = Extract<CardPainel, { tipo: T }>;

interface Do<T extends CardPainel["tipo"]> {
  card: De<T>;
  aoMudar: (c: CardPainel) => void;
}

const MODOS = [
  ["burndown", "Burndown"],
  ["velocidade", "Velocidade"],
] as const;

// as pastas de sprints (055-J) de todos os espaços que a pessoa vê, com o espaço na frente
function usePastasDeSprints() {
  const espacos = useArvore().data ?? [];
  return espacos.flatMap((e) =>
    e.pastas.filter(ehPastaDeSprints).map((p) => [p.id, `${e.nome} / ${p.nome}`] as const),
  );
}

export function CamposDaSprint({ card, aoMudar }: Do<"sprint">) {
  const pastas = usePastasDeSprints();
  if (pastas.length === 0) {
    return (
      <p className="text-xs text-texto-2">
        Nenhuma pasta de sprints ainda. Ative as sprints num espaço para usar este card.
      </p>
    );
  }
  return (
    <div className="flex flex-wrap gap-2">
      <Escolha
        rotulo="Pasta de sprints"
        valor={card.pastaId}
        opcoes={[["", "Escolha a pasta"], ...pastas]}
        aoMudar={(pastaId) => aoMudar({ ...card, pastaId })}
      />
      <Escolha
        rotulo="Mostrar"
        valor={card.modo}
        opcoes={MODOS}
        aoMudar={(modo) => aoMudar({ ...card, modo })}
      />
    </div>
  );
}

// as metas ativas que a pessoa vê (055-H); a ordem do card é a da escolha
export function CamposDasMetas({ card, aoMudar }: Do<"metas">) {
  const metas = useMetas({});
  if (metas.isPending) return <p className="text-xs text-muted-foreground">Carregando metas…</p>;
  if (metas.isError) {
    return (
      <p role="alert" className="text-xs text-destructive">
        Não foi possível carregar as metas.{" "}
        <button type="button" className="underline" onClick={() => void metas.refetch()}>
          Tentar de novo
        </button>
      </p>
    );
  }
  const opcoes = metas.data.map((m) => ({ id: m.id, nome: `#${m.numero} ${m.nome}`, cor: m.cor }));
  return (
    <div className="flex flex-col gap-1">
      <span className="text-xs text-texto-2">Metas (até {MAXIMO_DE_METAS})</span>
      <EscolhaMultipla
        rotulo="Metas do card"
        opcoes={opcoes}
        escolhidos={card.metaIds}
        vazio="Escolha as metas"
        aoMudar={(metaIds) => aoMudar({ ...card, metaIds })}
      />
    </div>
  );
}
