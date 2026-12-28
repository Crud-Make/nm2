import type { RegistroEmRevisao } from "../api/tipos";
import { dataEHora, nomeDoUsuario, numero } from "../formatacao";

interface Props {
  itens: RegistroEmRevisao[];
  selecao: ReadonlySet<string>;
  aoSelecionar: (s: ReadonlySet<string>) => void;
  maximo: number;
}

const DECISOES = { liberar: "Liberado", manter_restrito: "Mantido restrito" } as const;

// só a cópia mascarada: título sanitizado, caminhos e trechos com a máscara (spec 094, Fase 2, item 4)
export function TabelaDeRevisao({ itens, selecao, aoSelecionar, maximo }: Props) {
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
      <table className="w-full text-sm" aria-label="Registros sanitizados">
        <Cabecalho todos={ids.every((id) => selecao.has(id))} aoMarcar={(v) => marcar(ids, v)} />
        <tbody className="divide-y">
          {itens.map((r) => (
            <Linha
              key={r.idExterno}
              r={r}
              marcado={selecao.has(r.idExterno)}
              aoMarcar={(v) => marcar([r.idExterno], v)}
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
        <th className="py-1.5 pr-3 font-medium">Registro</th>
        <th className="py-1.5 pr-3 font-medium">Campos mascarados</th>
        <th className="py-1.5 font-medium">Última revisão</th>
      </tr>
    </thead>
  );
}

function Linha(props: { r: RegistroEmRevisao; marcado: boolean; aoMarcar: (v: boolean) => void }) {
  const { r } = props;
  return (
    <tr className="align-top">
      <td className="py-1.5 pr-2">
        <input
          type="checkbox"
          aria-label={`Selecionar ${r.idExterno}`}
          checked={props.marcado}
          onChange={(e) => props.aoMarcar(e.target.checked)}
        />
      </td>
      <td className="py-1.5 pr-3">
        <span className="block">{r.titulo ?? "Sem título"}</span>
        <span className="font-mono text-xs text-muted-foreground">
          {r.idExterno} · linha {numero(r.linha)}
        </span>
        {r.aRevisar && <span className="ml-1 text-xs text-atencao">a revisar</span>}
      </td>
      <td className="py-1.5 pr-3">
        <Trechos r={r} />
      </td>
      <td className="py-1.5">
        <UltimaRevisao u={r.ultimaRevisao} />
      </td>
    </tr>
  );
}

function Trechos({ r }: { r: RegistroEmRevisao }) {
  const comTrecho = new Set(r.trechos.map((t) => t.campo));
  return (
    <ul className="space-y-1">
      {r.trechos.map((t, i) => (
        <li key={`${t.campo}-${i}`}>
          <span className="font-mono text-xs">{t.campo}</span>
          <span className="block text-xs break-all text-muted-foreground">
            {t.valorSanitizado ?? "valor não encontrado"}
          </span>
        </li>
      ))}
      {r.camposSanitizados
        .filter((c) => !comTrecho.has(c))
        .map((c) => (
          <li key={c} className="font-mono text-xs">
            {c}
          </li>
        ))}
    </ul>
  );
}

function UltimaRevisao({ u }: { u: RegistroEmRevisao["ultimaRevisao"] }) {
  if (u == null) return <span className="text-muted-foreground">Nunca revisado</span>;
  return (
    <span className="block">
      <span className="font-medium">{DECISOES[u.decisao]}</span> em {dataEHora(u.em)}
      <span className="block text-xs">{u.motivo}</span>
      <span className="block text-xs text-muted-foreground">
        por {nomeDoUsuario(u.por, u.porNome)}
      </span>
    </span>
  );
}
