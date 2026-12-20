import { DIMENSOES, type PermissaoDoRegistro } from "../api/tipos";
import { ESTADOS_DA_DIMENSAO, NOMES_DAS_DIMENSOES, valorDaDimensao } from "../formatacao";

interface Props {
  itens: PermissaoDoRegistro[];
  selecao: ReadonlySet<string>;
  aoSelecionar: (s: ReadonlySet<string>) => void;
  maximo: number;
}

export function TabelaDePermissoes({ itens, selecao, aoSelecionar, maximo }: Props) {
  const ids = itens.map((i) => i.idExterno);
  const marcar = (alvo: string[], ligar: boolean) => {
    const nova = new Set(selecao);
    for (const id of alvo) {
      if (!ligar) nova.delete(id);
      else if (nova.size < maximo) nova.add(id);
    }
    aoSelecionar(nova);
  };
  return (
    <div className="overflow-x-auto">
      <table className="w-full text-sm">
        <Cabecalho todos={ids.every((id) => selecao.has(id))} aoMarcar={(v) => marcar(ids, v)} />
        <tbody className="divide-y">
          {itens.map((p) => (
            <Linha
              key={p.idExterno}
              p={p}
              marcado={selecao.has(p.idExterno)}
              aoMarcar={(v) => marcar([p.idExterno], v)}
            />
          ))}
        </tbody>
      </table>
    </div>
  );
}

function Cabecalho({ todos, aoMarcar }: { todos: boolean; aoMarcar: (v: boolean) => void }) {
  return (
    <thead className="text-left text-xs text-muted-foreground">
      <tr className="border-b">
        <th className="py-1.5 pr-2">
          <input
            type="checkbox"
            aria-label="Selecionar a página"
            checked={todos}
            onChange={(e) => aoMarcar(e.target.checked)}
          />
        </th>
        <th className="py-1.5 pr-3 font-medium">ID do ClickUp</th>
        {DIMENSOES.map((d) => (
          <th key={d} className="py-1.5 pr-3 font-medium">
            {NOMES_DAS_DIMENSOES[d]}
          </th>
        ))}
        <th className="py-1.5 font-medium">Visível à equipe</th>
      </tr>
    </thead>
  );
}

function Linha(props: {
  p: PermissaoDoRegistro;
  marcado: boolean;
  aoMarcar: (v: boolean) => void;
}) {
  const { p } = props;
  return (
    <tr>
      <td className="py-1.5 pr-2">
        <input
          type="checkbox"
          aria-label={`Selecionar ${p.idExterno}`}
          checked={props.marcado}
          onChange={(e) => props.aoMarcar(e.target.checked)}
        />
      </td>
      <td className="py-1.5 pr-3 font-mono text-xs">
        {p.idExterno}
        {p.aRevisar === true && <span className="ml-1 font-sans text-atencao">a revisar</span>}
      </td>
      {DIMENSOES.map((d) => (
        <td key={d} className="py-1.5 pr-3">
          <span className={p[d].estado === "nao_identificada" ? "text-atencao" : undefined}>
            {ESTADOS_DA_DIMENSAO[p[d].estado]}
          </span>
          <span className="block font-mono text-xs break-all text-muted-foreground">
            {valorDaDimensao(d, p[d])}
          </span>
        </td>
      ))}
      <td className="py-1.5">{p.visivelAEquipe ? "Sim" : "Não, só admin"}</td>
    </tr>
  );
}
