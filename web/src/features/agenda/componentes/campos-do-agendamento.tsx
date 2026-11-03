import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import type { ConfigAgendamento } from "../api/config";
import { Campo, Hora, Numero } from "./campos-basicos";

const DIAS = ["Dom", "Seg", "Ter", "Qua", "Qui", "Sex", "Sáb"];

interface Props {
  config: ConfigAgendamento;
  mudar: (mudanca: Partial<ConfigAgendamento>) => void;
}

export function CamposDoAgendamento({ config, mudar }: Props) {
  return (
    <>
      <Identificacao config={config} mudar={mudar} />
      <Dias config={config} mudar={mudar} />
      <Expediente config={config} mudar={mudar} />
      <Limites config={config} mudar={mudar} />
      <Faixas config={config} mudar={mudar} />
      <Campo id="ag-template" rotulo="Template de confirmação (fora da janela de 24 h)">
        <Input
          id="ag-template"
          maxLength={512}
          placeholder="vazio = sem template"
          value={config.templateConfirmacao ?? ""}
          onChange={(e) =>
            mudar({ templateConfirmacao: e.target.value.trim() === "" ? null : e.target.value })
          }
        />
      </Campo>
    </>
  );
}

function Identificacao({ config, mudar }: Props) {
  return (
    <div className="grid gap-4 sm:grid-cols-2">
      <Campo id="ag-nome" rotulo="Nome do escritório">
        <Input
          id="ag-nome"
          maxLength={120}
          value={config.nomeEscritorio}
          onChange={(e) => mudar({ nomeEscritorio: e.target.value })}
        />
      </Campo>
      <Campo id="ag-endereco" rotulo="Endereço">
        <Input
          id="ag-endereco"
          maxLength={300}
          value={config.endereco}
          onChange={(e) => mudar({ endereco: e.target.value })}
        />
      </Campo>
    </div>
  );
}

function Dias({ config, mudar }: Props) {
  const alternar = (dia: number) => {
    const tem = config.diasSemana.includes(dia);
    if (tem && config.diasSemana.length === 1) return;
    mudar({
      diasSemana: tem
        ? config.diasSemana.filter((d) => d !== dia)
        : [...config.diasSemana, dia].sort((a, b) => a - b),
    });
  };
  return (
    <fieldset>
      <legend className="mb-2 text-sm font-medium">Dias de atendimento</legend>
      <div className="flex flex-wrap gap-3">
        {DIAS.map((nome, dia) => (
          <label key={nome} className="flex items-center gap-1.5 text-sm">
            <input
              type="checkbox"
              checked={config.diasSemana.includes(dia)}
              onChange={() => alternar(dia)}
            />
            {nome}
          </label>
        ))}
      </div>
    </fieldset>
  );
}

function Expediente({ config, mudar }: Props) {
  return (
    <div className="grid gap-4 sm:grid-cols-4">
      <Hora id="ag-abre" rotulo="Abre" valor={config.abre} aoMudar={(abre) => mudar({ abre })} />
      <Hora
        id="ag-fecha"
        rotulo="Fecha"
        valor={config.fecha}
        aoMudar={(fecha) => mudar({ fecha })}
      />
      <Hora
        id="ag-pausa-ini"
        rotulo="Pausa de"
        valor={config.pausaInicio}
        aoMudar={(pausaInicio) => mudar({ pausaInicio })}
      />
      <Hora
        id="ag-pausa-fim"
        rotulo="Pausa até"
        valor={config.pausaFim}
        aoMudar={(pausaFim) => mudar({ pausaFim })}
      />
    </div>
  );
}

function Limites({ config, mudar }: Props) {
  return (
    <div className="grid gap-4 sm:grid-cols-3">
      <Numero
        id="ag-duracao"
        rotulo="Duração (min)"
        valor={config.duracaoMin}
        min={15}
        max={240}
        aoMudar={(duracaoMin) => mudar({ duracaoMin })}
      />
      <Numero
        id="ag-antecedencia"
        rotulo="Antecedência mínima (min)"
        valor={config.antecedenciaMin}
        min={0}
        max={2880}
        aoMudar={(antecedenciaMin) => mudar({ antecedenciaMin })}
      />
      <Numero
        id="ag-horizonte"
        rotulo="Até quantos dias à frente"
        valor={config.horizonteDias}
        min={1}
        max={60}
        aoMudar={(horizonteDias) => mudar({ horizonteDias })}
      />
    </div>
  );
}

function Faixas({ config, mudar }: Props) {
  const faixas = config.preferido ?? [];
  return (
    <fieldset className="space-y-2">
      <legend className="mb-1 text-sm font-medium">Horários preferidos (aparecem primeiro)</legend>
      {faixas.map((faixa, i) => (
        <Faixa
          key={i}
          indice={i}
          faixa={faixa}
          aoMudar={(nova) => mudar({ preferido: faixas.map((f, j) => (j === i ? nova : f)) })}
          aoRemover={() => mudar({ preferido: faixas.filter((_, j) => j !== i) })}
        />
      ))}
      {faixas.length < 6 && (
        <Button
          variante="contorno"
          onClick={() => mudar({ preferido: [...faixas, { de: "09:00", ate: "11:00" }] })}
        >
          Adicionar faixa
        </Button>
      )}
    </fieldset>
  );
}

interface FaixaProps {
  indice: number;
  faixa: { de: string; ate: string };
  aoMudar: (faixa: { de: string; ate: string }) => void;
  aoRemover: () => void;
}

function Faixa({ indice, faixa, aoMudar, aoRemover }: FaixaProps) {
  return (
    <div className="flex items-end gap-2">
      <Hora
        id={`ag-pref-de-${indice}`}
        rotulo="De"
        valor={faixa.de}
        aoMudar={(de) => aoMudar({ ...faixa, de })}
      />
      <Hora
        id={`ag-pref-ate-${indice}`}
        rotulo="Até"
        valor={faixa.ate}
        aoMudar={(ate) => aoMudar({ ...faixa, ate })}
      />
      <Button variante="contorno" onClick={aoRemover}>
        Remover
      </Button>
    </div>
  );
}
