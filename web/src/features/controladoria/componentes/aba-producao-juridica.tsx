import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useMinutasDaPasta, type Minuta } from "../api/abas";
import {
  useDocumentosDaProducao,
  type DocumentoDaProducao,
} from "../api/agenda";
import type { Pasta } from "../api/pasta";
import { dataCurta } from "./formatos";
import { IniciarProducao } from "./iniciar-producao";

const ESTADO: Record<Minuta["estado"], { rotulo: string; classe: string }> = {
  gerando: { rotulo: "Gerando", classe: "text-muted-foreground" },
  aguardando_roteiro: {
    rotulo: "Aguardando roteiro",
    classe: "text-muted-foreground",
  },
  pronta: { rotulo: "Pronta", classe: "text-foreground" },
  falhou: { rotulo: "Falhou", classe: "text-destructive" },
  descartada: {
    rotulo: "Descartada",
    classe: "text-muted-foreground line-through",
  },
};

const SELO: Record<
  DocumentoDaProducao["status"],
  { rotulo: string; classe: string }
> = {
  rascunho: { rotulo: "Rascunho", classe: "text-muted-foreground" },
  finalizado: {
    rotulo: "Finalizado",
    classe: "text-emerald-600 dark:text-emerald-400",
  },
  protocolada: { rotulo: "Protocolada", classe: "text-foreground" },
};

// iniciar a produção, os documentos da Produção Jurídica e as minutas (spec 067, item 15)
export function AbaProducaoJuridica({ pasta }: { pasta: Pasta }) {
  return (
    <div className="space-y-6">
      <IniciarProducao pasta={pasta} />
      <DocumentosDaProducao pastaId={pasta.id} />
      <section aria-label="Minutas" className="space-y-2">
        <h2 className="text-sm font-semibold">Minutas</h2>
        <Minutas pasta={pasta} />
      </section>
    </div>
  );
}

function DocumentosDaProducao({ pastaId }: { pastaId: string }) {
  const documentos = useDocumentosDaProducao(pastaId);
  return (
    <section
      aria-label="Documentos deste cliente na Produção Jurídica"
      className="space-y-2"
    >
      <h2 className="text-sm font-semibold">
        Documentos deste cliente na Produção Jurídica
      </h2>
      {documentos.isPending ? (
        <Carregando rotulo="Carregando documentos">
          <Esqueleto className="h-16" />
        </Carregando>
      ) : documentos.isError ? (
        <EstadoErro
          mensagem="Não foi possível carregar os documentos. Tente de novo."
          aoTentar={() => void documentos.refetch()}
        />
      ) : documentos.data.length === 0 ? (
        <p className="text-sm text-muted-foreground">
          Nenhum documento produzido para este cliente.
        </p>
      ) : (
        <ul className="divide-y rounded-md border">
          {documentos.data.map((d) => (
            <li
              key={d.id}
              className="flex items-center gap-3 px-4 py-2.5 text-sm"
            >
              <span className="min-w-0 flex-1 truncate font-medium">
                {d.nome}
              </span>
              {d.processo !== undefined && (
                <span className="hidden text-xs text-muted-foreground tabular-nums sm:block">
                  {d.processo.numero}
                </span>
              )}
              <span className={`shrink-0 text-xs ${SELO[d.status].classe}`}>
                {SELO[d.status].rotulo}
              </span>
              <span className="w-20 shrink-0 text-right text-xs text-muted-foreground tabular-nums">
                {dataCurta(d.atualizadoEm)}
              </span>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}

// peças do MinutoNM dos contatos ligados à pasta (031-E, cenário 38)
function Minutas({ pasta }: { pasta: Pasta }) {
  const minutas = useMinutasDaPasta(pasta.contatos.map((c) => c.id));
  if (pasta.contatos.length === 0) {
    return (
      <EstadoVazio titulo="Nenhum contato ligado">
        Ligue o contato do WhatsApp em Dados Pessoais para ver as peças dele
        aqui.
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
          <li
            key={m.id}
            className="flex items-center gap-3 px-4 py-2.5 text-sm"
          >
            <span className="min-w-0 flex-1 truncate font-medium">
              {m.titulo}
            </span>
            {m.contatoNome !== undefined && (
              <span className="hidden truncate text-xs text-muted-foreground sm:block">
                {m.contatoNome}
              </span>
            )}
            <span className={`shrink-0 text-xs ${estado.classe}`}>
              {estado.rotulo}
            </span>
            <span className="w-20 shrink-0 text-right text-xs text-muted-foreground tabular-nums">
              {dataCurta(m.atualizadaEm)}
            </span>
          </li>
        );
      })}
    </ul>
  );
}
