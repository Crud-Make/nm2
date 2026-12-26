import { Button } from "@/ui/button";

import { useChavesCanal, useRevogarChaveCanal, type ChaveCanal } from "../api/canal";
import { dataEHora } from "../formatacao";
import { COMPACTO } from "./cartao";

const quando = (iso?: string | null) => (iso ? dataEHora(iso) : "—");

// chaves do canal sem o segredo; revogar corta a próxima chamada do Claude
export function ChavesDoCanal() {
  const q = useChavesCanal();
  const revogar = useRevogarChaveCanal();
  return (
    <div className="space-y-2 text-sm">
      <h3 className="text-sm font-semibold">Chaves</h3>
      <Leitura carregando={q.isPending} erro={q.isError} aoTentar={() => void q.refetch()} />
      {q.data?.length === 0 && (
        <p className="text-muted-foreground">
          Nenhuma chave gerada. Sem chave, o Claude não envia bases.
        </p>
      )}
      {q.data !== undefined && q.data.length > 0 && (
        <Tabela
          itens={q.data}
          revogando={revogar.isPending ? revogar.variables : undefined}
          aoRevogar={(c) => {
            if (
              window.confirm(
                `Revogar a chave "${c.nome}"? O Claude para de enviar por ela na hora.`,
              )
            )
              revogar.mutate(c.id);
          }}
        />
      )}
      {revogar.isError && (
        <p role="alert" className="text-atencao">
          Não foi possível revogar a chave. Tente de novo.
        </p>
      )}
    </div>
  );
}

function Tabela(p: {
  itens: ChaveCanal[];
  revogando?: string;
  aoRevogar: (c: ChaveCanal) => void;
}) {
  return (
    <table className="w-full text-sm">
      <caption className="sr-only">Chaves do canal do Claude</caption>
      <thead>
        <tr className="border-b text-left text-muted-foreground">
          <th className="py-1 pr-4 font-medium">Nome</th>
          <th className="py-1 pr-4 font-medium">Criada em</th>
          <th className="py-1 pr-4 font-medium">Último uso</th>
          <th className="py-1 pr-4 font-medium">Revogada em</th>
          <th className="py-1" />
        </tr>
      </thead>
      <tbody>
        {p.itens.map((c) => (
          <Linha key={c.id} c={c} revogando={p.revogando === c.id} aoRevogar={p.aoRevogar} />
        ))}
      </tbody>
    </table>
  );
}

function Linha(p: { c: ChaveCanal; revogando: boolean; aoRevogar: (c: ChaveCanal) => void }) {
  const { c } = p;
  return (
    <tr className="border-b last:border-0">
      <td className="py-1 pr-4">{c.nome}</td>
      <td className="py-1 pr-4 whitespace-nowrap tabular-nums">{dataEHora(c.criadaEm)}</td>
      <td className="py-1 pr-4 whitespace-nowrap tabular-nums">{quando(c.usadaEm)}</td>
      <td className="py-1 pr-4 whitespace-nowrap tabular-nums">{quando(c.revogadaEm)}</td>
      <td className="py-1 text-right">
        {!c.revogadaEm && (
          <Button
            variante="contorno"
            className={COMPACTO}
            disabled={p.revogando}
            onClick={() => p.aoRevogar(c)}
          >
            Revogar
          </Button>
        )}
      </td>
    </tr>
  );
}

function Leitura(p: { carregando: boolean; erro: boolean; aoTentar: () => void }) {
  if (p.carregando)
    return (
      <p role="status" className="text-muted-foreground">
        Lendo as chaves…
      </p>
    );
  if (!p.erro) return null;
  return (
    <p role="alert" className="text-atencao">
      Não foi possível ler as chaves.{" "}
      <button type="button" className="underline" onClick={p.aoTentar}>
        Tentar de novo
      </button>
    </p>
  );
}
