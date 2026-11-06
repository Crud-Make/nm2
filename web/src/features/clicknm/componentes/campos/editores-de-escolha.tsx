import { useEquipe } from "../../api/arvore";
import { useTarefasDaLista } from "../../api/tarefas";
import { ErroPerto } from "../erro-perto";
import { EscolhaMultipla } from "../escolha-multipla";
import { ESTILO_DA_ENTRADA, type EditorProps } from "./tipos";
import { comoIds, comoTexto, ocultasEm } from "./valores";

// lista vazia limpa o campo: o contrato não guarda [] como valor
const idsOuNada = (ids: string[]) => (ids.length === 0 ? null : ids);

// a resposta sempre traz o id da opção; o contrato só o deixa opcional para a escrita
const opcoesDe = (config: EditorProps["campo"]["config"]) =>
  (config.opcoes ?? []).flatMap((o) => (o.id === undefined ? [] : [{ ...o, id: o.id }]));

interface UmaProps {
  rotulo: string;
  opcoes: readonly { id: string; nome: string; cor?: string }[];
  escolhido: string;
  aoGravar: (id: string | null) => void;
}

function EscolhaUnica({ rotulo, opcoes, escolhido, aoGravar }: UmaProps) {
  const cor = opcoes.find((o) => o.id === escolhido)?.cor;
  return (
    <div className="flex items-center gap-2">
      {cor !== undefined && (
        <span
          aria-hidden
          className="size-2.5 shrink-0 rounded-full" // unslop-ignore: ponto com a cor da opção, como no status
          style={{ backgroundColor: cor }}
        />
      )}
      <select
        aria-label={rotulo}
        value={escolhido}
        onChange={(e) => aoGravar(e.target.value === "" ? null : e.target.value)}
        className={ESTILO_DA_ENTRADA}
      >
        <option value="">—</option>
        {opcoes.map((o) => (
          <option key={o.id} value={o.id}>
            {o.nome}
          </option>
        ))}
      </select>
    </div>
  );
}

export function EditorListaSuspensa({ campo, valor, aoGravar }: EditorProps) {
  return (
    <EscolhaUnica
      rotulo={campo.nome}
      opcoes={opcoesDe(campo.config)}
      escolhido={comoTexto(valor)}
      aoGravar={aoGravar}
    />
  );
}

export function EditorEtiquetas({ campo, valor, aoGravar }: EditorProps) {
  return (
    <EscolhaMultipla
      rotulo={campo.nome}
      opcoes={opcoesDe(campo.config)}
      escolhidos={comoIds(valor)}
      vazio="Sem etiqueta"
      aoMudar={(ids) => aoGravar(idsOuNada(ids))}
    />
  );
}

export function EditorCaixa({ campo, valor, aoGravar }: EditorProps) {
  return (
    <label className="flex min-h-8 items-center">
      <input
        type="checkbox"
        aria-label={campo.nome}
        checked={valor === true}
        onChange={(e) => aoGravar(e.target.checked)}
      />
    </label>
  );
}

export function EditorPessoas({ campo, valor, aoGravar }: EditorProps) {
  const equipe = useEquipe();
  if (equipe.isError) return <ErroPerto texto="Não foi possível carregar a equipe." />;
  const opcoes = equipe.data ?? [];
  const ids = comoIds(valor);
  if (campo.config.varias !== true) {
    return (
      <EscolhaUnica
        rotulo={campo.nome}
        opcoes={opcoes}
        escolhido={ids[0] ?? ""}
        aoGravar={(id) => aoGravar(id === null ? null : [id])}
      />
    );
  }
  return (
    <EscolhaMultipla
      rotulo={campo.nome}
      opcoes={opcoes}
      escolhidos={ids}
      vazio="Ninguém"
      aoMudar={(escolhidos) => aoGravar(idsOuNada(escolhidos))}
    />
  );
}

export function EditorArquivos({ campo, valor, aoGravar, contexto }: EditorProps) {
  const ids = comoIds(valor);
  if (contexto.anexos.length === 0 && ids.length === 0) {
    return (
      <p className="pt-1.5 text-[13px] text-muted-foreground">
        A tarefa ainda não tem arquivos anexados.
      </p>
    );
  }
  return (
    <EscolhaMultipla
      rotulo={campo.nome}
      opcoes={contexto.anexos}
      escolhidos={ids}
      vazio="Nenhum arquivo escolhido"
      aoMudar={(escolhidos) => aoGravar(idsOuNada(escolhidos))}
    />
  );
}

const PRIMEIRA_PAGINA = { incluirFechadas: false, pagina: 1 };

// as tarefas abertas da lista configurada, ou da lista da própria tarefa: o contrato não tem busca por nome
export function EditorRelacao({ campo, valor, aoGravar, contexto }: EditorProps) {
  const lista = useTarefasDaLista(campo.config.listaId ?? contexto.listaId, PRIMEIRA_PAGINA);
  if (lista.isError) return <ErroPerto texto="Não foi possível carregar as tarefas da lista." />;
  if (lista.isPending) {
    return <p className="pt-1.5 text-[13px] text-muted-foreground">Carregando tarefas…</p>;
  }
  const ids = comoIds(valor);
  const daLista = lista.data.tarefas
    .filter((t) => t.id !== contexto.tarefaId)
    .map((t) => ({ id: t.id, nome: t.descricao }));
  const fora = ids
    .filter((id) => !daLista.some((t) => t.id === id))
    .map((id) => ({ id, nome: "Tarefa fechada ou em outra página" }));
  const ocultas = ocultasEm(valor);
  return (
    <div>
      <EscolhaMultipla
        rotulo={campo.nome}
        opcoes={[...fora, ...daLista]}
        escolhidos={ids}
        vazio="Nenhuma tarefa"
        aoMudar={(escolhidos) => aoGravar(idsOuNada(escolhidos))}
      />
      {ocultas > 0 && (
        <p className="px-2 text-[12px] text-muted-foreground">
          {ocultas === 1
            ? "Mais 1 tarefa de um espaço privado, que você não vê"
            : `Mais ${ocultas} tarefas de um espaço privado, que você não vê`}
        </p>
      )}
    </div>
  );
}
