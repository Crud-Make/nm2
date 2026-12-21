import { DIMENSOES, type NomeDaDimensao, type PermissaoDoRegistro } from "../api/tipos";
import { Button } from "@/ui/button";

import {
  dataEHora,
  ESTADOS_DA_DIMENSAO,
  NOMES_DAS_DIMENSOES,
  nomeDoUsuario,
  valorDaDimensao,
} from "../formatacao";
import { AvisoDeTravado } from "./aviso-de-travado";

interface Props {
  itens: PermissaoDoRegistro[];
  selecao: ReadonlySet<string>;
  aoSelecionar: (s: ReadonlySet<string>) => void;
  maximo: number;
  aoVerHistorico: (idExterno: string) => void;
}

export function TabelaDePermissoes({
  itens,
  selecao,
  aoSelecionar,
  maximo,
  aoVerHistorico,
}: Props) {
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
              aoVerHistorico={() => aoVerHistorico(p.idExterno)}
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
        <th className="py-1.5 pr-3 font-medium">Visível à equipe</th>
        <th className="py-1.5 pr-3 font-medium">Validada por</th>
        <th className="py-1.5 font-medium">
          <span className="sr-only">Ações</span>
        </th>
      </tr>
    </thead>
  );
}

function Linha(props: {
  p: PermissaoDoRegistro;
  marcado: boolean;
  aoMarcar: (v: boolean) => void;
  aoVerHistorico: () => void;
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
        <CelulaDaDimensao key={d} nome={d} p={p} />
      ))}
      <td className="py-1.5 pr-3">{p.visivelAEquipe ? "Sim" : "Não, só admin"}</td>
      <td className="py-1.5 pr-3">{validacao(p)}</td>
      <td className="py-1.5">
        <Button variante="fantasma" className="h-8" onClick={props.aoVerHistorico}>
          Ver histórico
        </Button>
      </td>
    </tr>
  );
}

const validacao = (p: PermissaoDoRegistro) =>
  p.validadaEm == null
    ? "Ainda não validada"
    : `${nomeDoUsuario(p.validadaPor, p.validadaPorNome)} em ${dataEHora(p.validadaEm)}`;

function CelulaDaDimensao({ nome, p }: { nome: NomeDaDimensao; p: PermissaoDoRegistro }) {
  const d = p[nome];
  return (
    <td className="py-1.5 pr-3">
      <span className={d.estado === "nao_identificada" ? "text-atencao" : undefined}>
        {ESTADOS_DA_DIMENSAO[d.estado]}
      </span>
      <span className="block text-xs text-muted-foreground">{valorDaDimensao(nome, d, p)}</span>
      {nome === "cliente" && p.clienteTravado === true && <AvisoDeTravado />}
    </td>
  );
}
