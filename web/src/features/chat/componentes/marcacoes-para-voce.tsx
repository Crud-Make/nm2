import { useMarcacoes, type Marcacao } from "../api/mencoes";
import { horaDaLista, iniciais } from "../formatacao";

// Spec 074, cenário 10: só quem foi marcado vê; o clique abre a pasta (ou a conversa) e a leitura zera
export function MarcacoesParaVoce({
  aoAbrir,
}: {
  aoAbrir: (m: Marcacao) => void;
}) {
  const marcacoes = useMarcacoes();
  const itens = marcacoes.data?.itens ?? [];
  return (
    <section aria-labelledby="marcacoes-titulo" className="border-b">
      <h2
        id="marcacoes-titulo"
        className="px-3 pt-3 pb-1 text-xs font-semibold text-muted-foreground"
      >
        Marcações para você
        {marcacoes.data !== undefined && marcacoes.data.total > 0 && (
          <span className="ml-1 tabular-nums">({marcacoes.data.total})</span>
        )}
      </h2>
      {marcacoes.isError && itens.length === 0 ? (
        <p className="px-3 pb-3 text-sm text-muted-foreground">
          Não deu para ler as marcações agora.
        </p>
      ) : itens.length === 0 ? (
        <p className="px-3 pb-3 text-sm text-muted-foreground">
          {marcacoes.isPending
            ? "Carregando…"
            : "Ninguém te marcou desde a última leitura."}
        </p>
      ) : (
        <ul className="max-h-80 overflow-y-auto pb-1">
          {itens.map((m) => (
            <li key={m.mensagemId}>
              <button
                type="button"
                onClick={() => aoAbrir(m)}
                className="flex w-full gap-2 px-3 py-2 text-left hover:bg-pairar focus-visible:bg-pairar focus-visible:outline-none"
              >
                <span
                  aria-hidden
                  className="grid size-8 shrink-0 place-items-center rounded-full bg-muted text-xs font-semibold"
                >
                  {iniciais(m.autor.nome)}
                </span>
                <span className="min-w-0 flex-1">
                  <span className="flex items-baseline gap-2">
                    <span className="min-w-0 flex-1 truncate text-sm">
                      <span className="font-medium">{m.autor.nome}</span> te
                      marcou em{" "}
                      <span className="font-medium">{m.conversa}</span>
                    </span>
                    <span className="shrink-0 text-xs text-muted-foreground tabular-nums">
                      {horaDaLista(m.criadaEm)}
                    </span>
                  </span>
                  <span className="line-clamp-2 text-sm text-muted-foreground">
                    {m.trecho}
                  </span>
                </span>
              </button>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
