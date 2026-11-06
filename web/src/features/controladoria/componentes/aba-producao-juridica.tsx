import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useMinutasDaPasta, type Minuta } from "../api/abas";
import type { Pasta } from "../api/pasta";
import { dataCurta } from "./formatos";

const ESTADO: Record<Minuta["estado"], { rotulo: string; classe: string }> = {
  gerando: { rotulo: "Gerando", classe: "text-muted-foreground" },
  aguardando_roteiro: { rotulo: "Aguardando roteiro", classe: "text-muted-foreground" },
  pronta: { rotulo: "Pronta", classe: "text-foreground" },
  falhou: { rotulo: "Falhou", classe: "text-destructive" },
  descartada: { rotulo: "Descartada", classe: "text-muted-foreground line-through" },
};

// peças da Produção Jurídica dos contatos ligados à pasta (031-E, cenário 38)
export function AbaProducaoJuridica({ pasta }: { pasta: Pasta }) {
  const minutas = useMinutasDaPasta(pasta.contatos.map((c) => c.id));
  if (pasta.contatos.length === 0) {
    return (
      <EstadoVazio titulo="Nenhum contato ligado">
        Ligue o contato do WhatsApp em Dados Pessoais para ver as peças dele aqui.
      </EstadoVazio>
    );
  }
  if (minutas.carregando) {
    return (
      <Carregando rotulo="Carregando peças">
        <Esqueleto className="h-24" />
      </Carregando>
    );
  }
  if (minutas.erro) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar as peças. Confira a conexão e tente de novo."
        aoTentar={minutas.tentar}
      />
    );
  }
  if (minutas.dados.length === 0) {
    return <EstadoVazio titulo="Nenhuma peça nesta pasta ainda" />;
  }
  return <ListaDeMinutas minutas={minutas.dados} />;
}

function ListaDeMinutas({ minutas }: { minutas: Minuta[] }) {
  return (
    <ul className="divide-y rounded-md border">
      {minutas.map((m) => {
        const estado = ESTADO[m.estado];
        return (
          <li key={m.id} className="flex items-center gap-3 px-4 py-2.5 text-sm">
            <span className="min-w-0 flex-1 truncate font-medium">{m.titulo}</span>
            {m.contatoNome !== undefined && (
              <span className="hidden truncate text-xs text-muted-foreground sm:block">
                {m.contatoNome}
              </span>
            )}
            <span className={`shrink-0 text-xs ${estado.classe}`}>{estado.rotulo}</span>
            <span className="w-20 shrink-0 text-right text-xs text-muted-foreground tabular-nums">
              {dataCurta(m.atualizadaEm)}
            </span>
          </li>
        );
      })}
    </ul>
  );
}
