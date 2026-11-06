interface Opcao {
  id: string;
  nome: string;
  cor?: string;
}

interface Props {
  rotulo: string;
  opcoes: readonly Opcao[];
  escolhidos: readonly string[];
  vazio: string;
  aoMudar: (ids: string[]) => void;
}

// lista que abre no lugar (details), com uma caixa por opção; o resumo mostra quem está escolhido
export function EscolhaMultipla({ rotulo, opcoes, escolhidos, vazio, aoMudar }: Props) {
  const nomes = opcoes.filter((o) => escolhidos.includes(o.id)).map((o) => o.nome);
  const alternar = (id: string) =>
    aoMudar(escolhidos.includes(id) ? escolhidos.filter((x) => x !== id) : [...escolhidos, id]);
  return (
    <details className="group text-[13px]">
      <summary
        aria-label={rotulo}
        className="flex min-h-8 cursor-pointer list-none items-center rounded-md px-2 hover:bg-pairar"
      >
        <span className={nomes.length === 0 ? "text-muted-foreground" : ""}>
          {nomes.length === 0 ? vazio : nomes.join(", ")}
        </span>
      </summary>
      <Opcoes rotulo={rotulo} opcoes={opcoes} escolhidos={escolhidos} aoAlternar={alternar} />
    </details>
  );
}

interface OpcoesProps {
  rotulo: string;
  opcoes: readonly Opcao[];
  escolhidos: readonly string[];
  aoAlternar: (id: string) => void;
}

function Opcoes({ rotulo, opcoes, escolhidos, aoAlternar }: OpcoesProps) {
  if (opcoes.length === 0) {
    return <p className="px-2 py-1 text-muted-foreground">Nada para escolher ainda.</p>;
  }
  return (
    <ul
      aria-label={rotulo}
      className="mt-1 flex max-h-48 flex-col gap-1 overflow-y-auto rounded-md border p-2"
    >
      {opcoes.map((o) => (
        <li key={o.id}>
          <label className="flex items-center gap-2">
            <input
              type="checkbox"
              checked={escolhidos.includes(o.id)}
              onChange={() => aoAlternar(o.id)}
            />
            {o.cor !== undefined && (
              <span
                aria-hidden
                className="size-2 rounded-full"
                style={{ backgroundColor: o.cor }}
              />
            )}
            {o.nome}
          </label>
        </li>
      ))}
    </ul>
  );
}
