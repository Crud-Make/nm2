import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useProcessosDaPasta, type Processo } from "../api/abas-ligadas";
import type { Pasta } from "../api/pasta";
import { dataSemHora } from "./formatos";

const SITUACAO: Record<Processo["situacao"], string> = {
  ativo: "Ativo",
  suspenso: "Suspenso",
  arquivado: "Arquivado",
};

interface Props {
  pasta: Pasta;
  aoAbrir: (processoId: string) => void;
}

// processos dos contatos ligados, pelo filtro cliente= (spec 067, item 16); a linha abre o processo
export function AbaProcessos({ pasta, aoAbrir }: Props) {
  const processos = useProcessosDaPasta(pasta.id);
  if (pasta.contatos.length === 0) {
    return (
      <EstadoVazio titulo="Nenhum contato ligado">
        Ligue o contato do WhatsApp em Dados Pessoais para ver os processos dele
        aqui.
      </EstadoVazio>
    );
  }
  if (processos.isPending) {
    return (
      <Carregando rotulo="Carregando processos">
        <Esqueleto className="h-24" />
      </Carregando>
    );
  }
  if (processos.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar os processos. Confira a conexão e tente de novo."
        aoTentar={() => void processos.refetch()}
      />
    );
  }
  if (processos.data.length === 0) {
    return <EstadoVazio titulo="Nenhum processo deste cliente" />;
  }
  // prazo mais próximo primeiro: é o que exige atenção
  const ordem = [...processos.data].sort((a, b) =>
    (a.proximoPrazo ?? "9999").localeCompare(b.proximoPrazo ?? "9999"),
  );
  return (
    <ul className="divide-y rounded-md border">
      {ordem.map((p) => (
        <LinhaDoProcesso key={p.id} processo={p} aoAbrir={aoAbrir} />
      ))}
    </ul>
  );
}

function LinhaDoProcesso({
  processo: p,
  aoAbrir,
}: {
  processo: Processo;
  aoAbrir: Props["aoAbrir"];
}) {
  return (
    <li className="flex flex-wrap items-center gap-x-3 gap-y-1 px-4 py-2.5 text-sm">
      <button
        type="button"
        onClick={() => aoAbrir(p.id)}
        className="font-medium tabular-nums underline-offset-2 hover:underline"
      >
        {p.numeroCnj}
      </button>
      <span className="min-w-0 flex-1 truncate text-xs text-muted-foreground">
        {[p.tribunal, p.area, p.parteContraria].filter(Boolean).join(" · ")}
      </span>
      <span className="text-xs text-muted-foreground">
        {SITUACAO[p.situacao]}
      </span>
      {p.proximoPrazo !== undefined ? (
        <span className="text-xs font-medium">
          Prazo {dataSemHora(p.proximoPrazo)}
        </span>
      ) : (
        p.diasParado !== undefined &&
        p.diasParado > 31 && (
          <span className="text-xs text-muted-foreground">
            Parado há {p.diasParado} dias
          </span>
        )
      )}
    </li>
  );
}
