import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { usePainelDaSemana } from "../../api/semana";
import { hora } from "./formato";
import { AoVivo } from "./pecas";
import { QuadroAudiencias } from "./quadro-audiencias";
import { QuadroFazer } from "./quadro-fazer";
import { QuadroFinanceiro } from "./quadro-financeiro";
import { QuadroPastas } from "./quadro-pastas";
import "./semana.css";

const GRADE = "grid gap-4 lg:grid-cols-2";

function EsqueletoDosQuadros() {
  return (
    <Carregando rotulo="Carregando a semana">
      <div className={GRADE}>
        {[0, 1, 2, 3].map((i) => (
          <div key={i} className="semana-quadro space-y-4 p-5">
            <Esqueleto className="h-4 w-40" />
            <Esqueleto className="h-10 w-24" />
            <Esqueleto className="h-28 w-full" />
            <Esqueleto className="h-4 w-3/4" />
          </div>
        ))}
      </div>
    </Carregando>
  );
}

export function QuadrosDaSemana() {
  const consulta = usePainelDaSemana();
  const dados = consulta.data;
  return (
    <div className="semana space-y-3">
      <div className="flex items-baseline justify-between gap-3">
        <h2 className="text-base font-semibold">Sua semana</h2>
        {dados !== undefined && <AoVivo atualizadoEm={hora(consulta.dataUpdatedAt)} />}
      </div>
      {consulta.isPending && <EsqueletoDosQuadros />}
      {consulta.isError && dados === undefined && (
        <div className="semana-quadro">
          <EstadoErro
            mensagem="Não foi possível carregar a semana"
            aoTentar={() => void consulta.refetch()}
          />
        </div>
      )}
      {dados !== undefined && (
        <div className={GRADE}>
          <QuadroAudiencias dados={dados.audiencias} hoje={dados.hoje} />
          <QuadroFazer dados={dados.fazer} hoje={dados.hoje} />
          <QuadroPastas dados={dados.pastas} />
          <QuadroFinanceiro
            dados={dados.financeiro}
            dias={dados.audiencias.porDia.map((d) => d.dia)}
            hoje={dados.hoje}
          />
        </div>
      )}
    </div>
  );
}
