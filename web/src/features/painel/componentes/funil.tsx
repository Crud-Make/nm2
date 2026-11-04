import type { PainelEmpresarial } from "../api/painel";
import { tomDaEtapa } from "../formatacao";
import { Bloco, LinkDoBloco } from "./pecas";

function maiorQuantidade(etapas: PainelEmpresarial["funil"]["etapas"]): number {
  let maior = 1;
  for (const etapa of etapas) if (etapa.quantidade > maior) maior = etapa.quantidade;
  return maior;
}

export function FunilDoPainel({ dados }: { dados: PainelEmpresarial }) {
  const total = dados.funil.emAndamento;
  const maior = maiorQuantidade(dados.funil.etapas);
  return (
    <Bloco
      icone="funil"
      titulo="Funil de vendas"
      subtitulo={`${total} ${total === 1 ? "contato" : "contatos"} em andamento`}
      acao={<LinkDoBloco href="/funil-vendas">Abrir</LinkDoBloco>}
    >
      {total === 0 ? (
        <p className="py-8 text-center text-sm text-muted-foreground">
          Nenhum contato no funil ainda.
        </p>
      ) : (
        <div className="space-y-2.5">
          {dados.funil.etapas.map((etapa, indice) => (
            <a key={etapa.id} href="/funil-vendas" className="block w-full text-left">
              <span className="flex min-w-0 items-baseline gap-2">
                <span className="flex-1 truncate text-xs text-muted-foreground">{etapa.nome}</span>
                <span className="text-base tabular-nums">{etapa.quantidade}</span>
              </span>
              <span className="mt-1.5 block h-2 overflow-hidden rounded-full bg-muted">
                <span
                  className="block h-full"
                  style={{
                    width: `${Math.max(etapa.quantidade > 0 ? 4 : 0, (etapa.quantidade / maior) * 100)}%`,
                    background: tomDaEtapa(indice),
                  }}
                />
              </span>
            </a>
          ))}
        </div>
      )}
    </Bloco>
  );
}
