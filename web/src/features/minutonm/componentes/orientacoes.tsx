import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useHabilidades } from "../api/habilidades";
import { FormularioDeOrientacao, LinhaDaOrientacao } from "./orientacao";

// orientações do escritório: todas as ativas entram em cada geração (spec 019, item 5)
export function Orientacoes() {
  const consulta = useHabilidades();
  return (
    <section aria-labelledby="titulo-orientacoes" className="space-y-3">
      <h2 id="titulo-orientacoes" className="text-base font-semibold">
        Orientações
      </h2>
      <p className="text-sm text-muted-foreground">
        Regras que a IA segue em toda minuta do escritório. A minuta pronta
        mostra quais entraram.
      </p>
      <FormularioDeOrientacao />
      {consulta.isPending ? (
        <Carregando rotulo="Lendo as orientações">
          <Esqueleto className="h-16 w-full" />
        </Carregando>
      ) : consulta.isError ? (
        <EstadoErro
          mensagem="Não foi possível ler as orientações."
          aoTentar={() => void consulta.refetch()}
        />
      ) : consulta.data.length === 0 ? (
        <EstadoVazio titulo="Nenhuma orientação escrita">
          Sem orientações, a minuta segue só o modelo e o contexto do caso.
        </EstadoVazio>
      ) : (
        <ul className="divide-y border-y">
          {consulta.data.map((h) => (
            <LinhaDaOrientacao key={h.id} habilidade={h} />
          ))}
        </ul>
      )}
    </section>
  );
}
