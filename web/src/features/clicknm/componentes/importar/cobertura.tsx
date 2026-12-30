import type { Importacao } from "../../api/importacoes";
import { contar, rotuloDoItem } from "./textos";

interface Props {
  itens: NonNullable<Importacao["cobertura"]>;
  noCaco: boolean;
  // o servidor conta as falhas pela lista do relatório, que tem limite
  foraDaConta: number;
}

// quanto do ClickUp já está no NM, somando as rodadas, e se foi à memória do Caco (spec 102, cenário 19)
export function Cobertura({ itens, noCaco, foraDaConta }: Props) {
  return (
    <section aria-label="Cobertura" className="flex flex-col gap-2">
      <h3 className="text-[14px] font-semibold">Cobertura</h3>
      <table className="w-full max-w-md text-[13px]">
        <thead>
          <tr className="h-7 border-b text-xs text-muted-foreground">
            <th className="text-left font-normal">Tipo</th>
            <th className="text-right font-normal">Já vieram</th>
            <th className="text-right font-normal">De fora</th>
          </tr>
        </thead>
        <tbody>
          {itens.map((i) => (
            <tr key={i.tipo} className="h-7 border-b last:border-b-0">
              <th scope="row" className="text-left font-normal text-texto-2">
                {rotuloDoItem(i.tipo)}
              </th>
              <td className="text-right tabular-nums">{i.trazidos.toLocaleString("pt-BR")}</td>
              <td className="text-right tabular-nums">{i.fora.toLocaleString("pt-BR")}</td>
            </tr>
          ))}
        </tbody>
      </table>
      {foraDaConta > 0 && (
        <p className="text-[13px]">
          Mais{" "}
          {contar(
            foraDaConta,
            "não importado passou do limite do relatório e não está",
            "não importados passaram do limite do relatório e não estão",
          )}{" "}
          nesta conta.
        </p>
      )}
      <p className="text-[13px] text-muted-foreground">
        {noCaco
          ? "A última rodada levou à memória do Caco o histórico e os anexos das tarefas de cliente com processamento autorizado, e os Docs novos ou mudados. O que é de espaço fechado no NM não foi."
          : "A última rodada não levou nada à memória do Caco. Ele lê direto do NM as tarefas que a pessoa pode ver, com subtarefas, comentários, checklists e histórico."}
      </p>
    </section>
  );
}
