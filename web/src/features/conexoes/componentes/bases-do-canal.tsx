import { useBasesCanal, type BaseCanal } from "../api/canal";
import { dataEHora } from "../formatacao";

const ESTADO: Record<BaseCanal["estado"], string> = {
  indexando: "Indexando",
  pronta: "Pronta",
  falha: "Falha",
  arquivada: "Arquivada",
};

// falha primeiro: é o que pede atenção
const ORDEM: Record<BaseCanal["estado"], number> = {
  falha: 0,
  indexando: 1,
  pronta: 2,
  arquivada: 3,
};

// bases que chegaram pelo canal, com o estado da indexação no Caco
export function BasesDoCanal() {
  const q = useBasesCanal();
  return (
    <div className="space-y-2 text-sm">
      <h3 className="text-sm font-semibold">Bases recebidas</h3>
      {q.isPending && (
        <p role="status" className="text-muted-foreground">
          Lendo as bases…
        </p>
      )}
      {q.isError && (
        <p role="alert" className="text-atencao">
          Não foi possível ler as bases.{" "}
          <button type="button" className="underline" onClick={() => void q.refetch()}>
            Tentar de novo
          </button>
        </p>
      )}
      {q.data?.length === 0 && (
        <p className="text-muted-foreground">Nenhuma base chegou pelo canal ainda.</p>
      )}
      {q.data !== undefined && q.data.length > 0 && (
        <Tabela itens={[...q.data].sort((a, b) => ORDEM[a.estado] - ORDEM[b.estado])} />
      )}
    </div>
  );
}

function Tabela({ itens }: { itens: BaseCanal[] }) {
  return (
    <div className="max-h-80 overflow-auto">
      <table className="w-full text-sm">
        <caption className="sr-only">Bases recebidas pelo canal do Claude</caption>
        <thead>
          <tr className="border-b text-left text-muted-foreground">
            <th className="py-1 pr-4 font-medium">Nome</th>
            <th className="py-1 pr-4 font-medium">Chave</th>
            <th className="py-1 pr-4 font-medium">Estado</th>
            <th className="py-1 pr-4 text-right font-medium">Trechos</th>
            <th className="py-1 font-medium">Atualizada em</th>
          </tr>
        </thead>
        <tbody>
          {itens.map((b) => (
            <tr key={b.chave} className="border-b last:border-0">
              <td className="py-1 pr-4">{b.nome}</td>
              <td className="py-1 pr-4 font-mono text-xs">{b.chave}</td>
              <td className={`py-1 pr-4 ${b.estado === "falha" ? "text-atencao" : ""}`}>
                {ESTADO[b.estado]}
              </td>
              <td className="py-1 pr-4 text-right tabular-nums">
                {b.trechos === undefined ? "—" : b.trechos.toLocaleString("pt-BR")}
              </td>
              <td className="py-1 whitespace-nowrap tabular-nums">{dataEHora(b.atualizadaEm)}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
