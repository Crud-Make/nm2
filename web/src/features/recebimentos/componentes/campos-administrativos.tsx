import type { Formulario } from "../formulario";
import { CampoData, CampoDinheiro, CampoTexto } from "./campo";

interface Props {
  formulario: Formulario;
  aoMudar: (parte: Partial<Formulario>) => void;
}

export function CamposAdministrativos({ formulario, aoMudar }: Props) {
  return (
    <div className="grid gap-3 sm:grid-cols-2">
      <Identificacao formulario={formulario} aoMudar={aoMudar} />
      <Valores formulario={formulario} aoMudar={aoMudar} />
    </div>
  );
}

function Identificacao({ formulario, aoMudar }: Props) {
  return (
    <>
      <CampoTexto
        id="rec-nb"
        rotulo="Número do benefício (NB)"
        valor={formulario.numeroBeneficio}
        mono
        aoMudar={(numeroBeneficio) => aoMudar({ numeroBeneficio })}
      />
      <CampoTexto
        id="rec-tipo-beneficio"
        rotulo="Tipo do benefício"
        valor={formulario.tipoBeneficio}
        placeholder="Aposentadoria por invalidez"
        aoMudar={(tipoBeneficio) => aoMudar({ tipoBeneficio })}
      />
      <CampoData
        id="rec-deferimento"
        rotulo="Data do deferimento"
        valor={formulario.dataDeferimento}
        aoMudar={(dataDeferimento) => aoMudar({ dataDeferimento })}
      />
      <CampoData
        id="rec-prevista"
        rotulo="Data prevista de pagamento (INSS)"
        valor={formulario.dataPrevistaPagamento}
        aoMudar={(dataPrevistaPagamento) => aoMudar({ dataPrevistaPagamento })}
      />
    </>
  );
}

function Valores({ formulario, aoMudar }: Props) {
  return (
    <>
      <CampoDinheiro
        id="rec-mensal"
        rotulo="Valor mensal do benefício"
        centavos={formulario.valorMensalCentavos}
        aoMudar={(valorMensalCentavos) => aoMudar({ valorMensalCentavos })}
      />
      <CampoDinheiro
        id="rec-atrasados"
        rotulo="Valor dos atrasados"
        centavos={formulario.valorAtrasadosCentavos}
        aoMudar={(valorAtrasadosCentavos) =>
          aoMudar({ valorAtrasadosCentavos })
        }
      />
    </>
  );
}
