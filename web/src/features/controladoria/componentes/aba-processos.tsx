import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useProcessosDaPasta, type Processo } from "../api/abas-ligadas";
import type { Pasta } from "../api/pasta";
import { dataSemHora } from "./formatos";

const SITUACAO: Record<Processo["situacao"], string> = {
  ativo: "Ativo",
  suspenso: "Suspenso",
  arquivado: "Arquivado",
};

// processos dos contatos ligados, pela API da 026 (031-E, cenário 36)
export function AbaProcessos({ pasta }: { pasta: Pasta }) {
  const processos = useProcessosDaPasta(pasta.contatos.map((c) => c.id));
  if (pasta.contatos.length === 0) {
    return (
      <EstadoVazio titulo="Nenhum contato ligado">
        Ligue o contato do WhatsApp em Dados Pessoais para ver os processos dele aqui.
      </EstadoVazio>
    );
  }
  if (processos.carregando) {
    return (
      <Carregando rotulo="Carregando processos">
        <Esqueleto className="h-24" />
      </Carregando>
    );
  }
  if (processos.erro) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar os processos. Confira a conexão e tente de novo."
        aoTentar={processos.tentar}
      />
    );
  }
  if (processos.dados.length === 0) {
    return <EstadoVazio titulo="Nenhum processo deste cliente" />;
  }
  // prazo mais próximo primeiro: é o que exige atenção
  const ordem = [...processos.dados].sort((a, b) =>
    (a.proximoPrazo ?? "9999").localeCompare(b.proximoPrazo ?? "9999"),
  );
  return (
    <ul className="divide-y rounded-md border">
      {ordem.map((p) => (
        <LinhaDoProcesso key={p.id} processo={p} />
      ))}
    </ul>
  );
}

function LinhaDoProcesso({ processo: p }: { processo: Processo }) {
  return (
    <li className="flex flex-wrap items-center gap-x-3 gap-y-1 px-4 py-2.5 text-sm">
      <span className="font-medium tabular-nums">{p.numeroCnj}</span>
      <span className="min-w-0 flex-1 truncate text-xs text-muted-foreground">
        {[p.tribunal, p.area, p.parteContraria].filter(Boolean).join(" · ")}
      </span>
      <span className="text-xs text-muted-foreground">{SITUACAO[p.situacao]}</span>
      {p.proximoPrazo !== undefined ? (
        <span className="text-xs font-medium">Prazo {dataSemHora(p.proximoPrazo)}</span>
      ) : (
        p.diasParado !== undefined &&
        p.diasParado > 31 && (
          <span className="text-xs text-muted-foreground">Parado há {p.diasParado} dias</span>
        )
      )}
    </li>
  );
}
