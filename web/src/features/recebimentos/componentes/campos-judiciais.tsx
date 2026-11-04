import type { Formulario } from "../formulario";
import { Campo, CampoData, CampoDinheiro, CampoTexto, SELETOR } from "./campo";

interface Props {
  formulario: Formulario;
  aoMudar: (parte: Partial<Formulario>) => void;
}

export function CamposJudiciais({ formulario, aoMudar }: Props) {
  return (
    <div className="grid gap-3 sm:grid-cols-2">
      <Processo formulario={formulario} aoMudar={aoMudar} />
      <Datas formulario={formulario} aoMudar={aoMudar} />
      <ValorEBanco formulario={formulario} aoMudar={aoMudar} />
    </div>
  );
}

function Processo({ formulario, aoMudar }: Props) {
  return (
    <>
      <TipoDePagamento
        tipo={formulario.tipoPagamento}
        aoMudar={(tipoPagamento) => aoMudar({ tipoPagamento })}
      />
      <CampoTexto
        id="rec-processo"
        rotulo="Número do processo"
        valor={formulario.numeroProcesso}
        mono
        aoMudar={(numeroProcesso) => aoMudar({ numeroProcesso })}
      />
      <CampoTexto
        id="rec-tribunal"
        rotulo="Tribunal"
        valor={formulario.tribunal}
        aoMudar={(tribunal) => aoMudar({ tribunal })}
      />
      <CampoTexto
        id="rec-vara"
        rotulo="Vara"
        valor={formulario.vara}
        aoMudar={(vara) => aoMudar({ vara })}
      />
    </>
  );
}

function Datas({ formulario, aoMudar }: Props) {
  return (
    <>
      <CampoData
        id="rec-expedicao"
        rotulo="Data da expedição"
        valor={formulario.dataExpedicao}
        aoMudar={(dataExpedicao) => aoMudar({ dataExpedicao })}
      />
      <CampoData
        id="rec-migracao"
        rotulo="Data da migração da RPV"
        valor={formulario.dataMigracaoRpv}
        aoMudar={(dataMigracaoRpv) => aoMudar({ dataMigracaoRpv })}
      />
      <CampoTexto
        id="rec-prazo"
        rotulo="Prazo esperado após migração (dias)"
        valor={formulario.prazoEsperadoDias}
        aoMudar={(prazoEsperadoDias) => aoMudar({ prazoEsperadoDias })}
      />
    </>
  );
}

function ValorEBanco({ formulario, aoMudar }: Props) {
  return (
    <>
      <CampoDinheiro
        id="rec-valor"
        rotulo="Valor"
        centavos={formulario.valorCentavos}
        aoMudar={(valorCentavos) => aoMudar({ valorCentavos })}
      />
      <div className="sm:col-span-2">
        <CampoTexto
          id="rec-banco"
          rotulo="Banco responsável pelo pagamento"
          valor={formulario.bancoResponsavel}
          aoMudar={(bancoResponsavel) => aoMudar({ bancoResponsavel })}
        />
      </div>
    </>
  );
}

function TipoDePagamento(p: {
  tipo: Formulario["tipoPagamento"];
  aoMudar: (tipo: Formulario["tipoPagamento"]) => void;
}) {
  return (
    <Campo id="rec-tipo-pagamento" rotulo="Tipo de pagamento">
      <select
        id="rec-tipo-pagamento"
        className={SELETOR}
        value={p.tipo}
        onChange={(evento) =>
          p.aoMudar(evento.target.value === "precatorio" ? "precatorio" : "rpv")
        }
      >
        <option value="rpv">RPV</option>
        <option value="precatorio">Precatório</option>
      </select>
    </Campo>
  );
}
