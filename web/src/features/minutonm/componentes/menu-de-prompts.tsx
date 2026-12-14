import { usePrompts, type PromptMinuta } from "../api/prompts";
import { NOMES_DO_MODO } from "../formatacao";
import { NOMES_DO_ESCOPO } from "../formatacao-da-biblioteca";
import { semAcento } from "./gatilho-da-caixa";
import { ErroDoMenu, LinhaDoMenu } from "./linha-do-menu";

interface Props {
  busca: string;
  aoEscolher: (prompt: PromptMinuta) => void;
}

// o "/" da caixa: os prompts que o advogado pode usar, filtrados pelo nome digitado
export function MenuDePrompts({ busca, aoEscolher }: Props) {
  const consulta = usePrompts();
  return (
    <div
      aria-label="Prompts salvos"
      className="max-h-72 overflow-y-auto rounded-lg border border-border bg-card p-1 shadow-md"
    >
      <Conteudo consulta={consulta} busca={busca} aoEscolher={aoEscolher} />
    </div>
  );
}

function Conteudo({
  consulta,
  busca,
  aoEscolher,
}: Props & { consulta: ReturnType<typeof usePrompts> }) {
  if (consulta.isPending) return <LinhaDoMenu texto="Lendo os prompts…" />;
  if (consulta.isError) {
    return (
      <ErroDoMenu
        mensagem="Não foi possível ler os prompts."
        aoTentar={() => void consulta.refetch()}
      />
    );
  }
  if (consulta.data.length === 0) {
    return (
      <LinhaDoMenu texto='Nenhum prompt salvo. Escreva a instrução e use "Salvar como prompt".' />
    );
  }
  const filtro = semAcento(busca);
  const achados = consulta.data.filter((p) =>
    semAcento(p.nome).includes(filtro),
  );
  if (achados.length === 0)
    return <LinhaDoMenu texto="Nenhum prompt com esse nome." />;
  return <Opcoes prompts={achados} aoEscolher={aoEscolher} />;
}

function Opcoes({
  prompts,
  aoEscolher,
}: {
  prompts: PromptMinuta[];
  aoEscolher: Props["aoEscolher"];
}) {
  return (
    <ul>
      {prompts.map((p) => (
        <li key={p.id}>
          <button
            type="button"
            className="w-full rounded-md px-2 py-1.5 text-left text-sm hover:bg-pairar"
            onClick={() => aoEscolher(p)}
          >
            <span className="block font-medium">{p.nome}</span>
            <span className="block text-muted-foreground">
              {NOMES_DO_MODO[p.modo]} · {NOMES_DO_ESCOPO[p.escopo]}
            </span>
          </button>
        </li>
      ))}
    </ul>
  );
}
