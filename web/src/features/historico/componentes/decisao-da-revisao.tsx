import { useState } from "react";

import { Button } from "@/ui/button";
import { Label } from "@/ui/label";

import type { DecisaoDaRevisao as Decisao } from "../api/revisao";
import { validarRevisao } from "../revisao";

interface Props {
  quantos: number;
  enviando: boolean;
  aoEnviar: (decisao: Decisao, motivo: string) => void;
}

const NOMES: Record<Decisao, string> = {
  liberar: "Liberar",
  manter_restrito: "Manter restrito",
};

type Pronta = { decisao: Decisao; motivo: string };

// decisão + motivo obrigatório, com confirmação antes de gravar (a decisão não pode ser apagada)
function useDecisao() {
  const [decisao, setDecisao] = useState<Decisao | "">("");
  const [motivo, setMotivo] = useState("");
  const [erro, setErro] = useState<string>();
  const [pronta, setPronta] = useState<Pronta>();
  const pedir = () => {
    const v = validarRevisao(decisao, motivo);
    setErro(v.ok ? undefined : v.erro);
    setPronta(v.ok ? { decisao: v.decisao, motivo: v.motivo } : undefined);
  };
  // mudar a decisão ou o motivo desfaz a confirmação pendente
  const escolher = (d: Decisao) => {
    setDecisao(d);
    setPronta(undefined);
  };
  const escrever = (m: string) => {
    setMotivo(m);
    setPronta(undefined);
  };
  return {
    decisao,
    motivo,
    erro,
    pronta,
    pedir,
    escolher,
    escrever,
    voltar: () => setPronta(undefined),
  };
}

export function DecisaoDaRevisao({ quantos, enviando, aoEnviar }: Props) {
  const { decisao, motivo, erro, pronta, pedir, escolher, escrever, voltar } = useDecisao();
  return (
    <div className="max-w-2xl space-y-3 border-l-2 border-[#0045d5] pl-3">
      <Escolha quantos={quantos} decisao={decisao} aoEscolher={escolher} />
      <Motivo valor={motivo} aoMudar={escrever} />
      {erro !== undefined && (
        <p role="alert" className="text-sm text-destructive">
          {erro}
        </p>
      )}
      {pronta === undefined ? (
        <Button disabled={enviando || quantos === 0} onClick={pedir}>
          Revisar {quantos} registro(s)
        </Button>
      ) : (
        <Confirmacao
          quantos={quantos}
          decisao={pronta.decisao}
          enviando={enviando}
          aoConfirmar={() => aoEnviar(pronta.decisao, pronta.motivo)}
          aoVoltar={voltar}
        />
      )}
    </div>
  );
}

interface PropsDaEscolha {
  quantos: number;
  decisao: Decisao | "";
  aoEscolher: (d: Decisao) => void;
}

function Escolha({ quantos, decisao, aoEscolher }: PropsDaEscolha) {
  return (
    <fieldset className="flex gap-4 text-sm">
      <legend className="mb-1 text-sm font-medium">Decisão para {quantos} registro(s)</legend>
      {(["liberar", "manter_restrito"] as const).map((d) => (
        <label key={d} className="flex items-center gap-1">
          <input
            type="radio"
            name="decisao-da-revisao"
            checked={decisao === d}
            onChange={() => aoEscolher(d)}
          />
          {NOMES[d]}
        </label>
      ))}
    </fieldset>
  );
}

function Motivo({ valor, aoMudar }: { valor: string; aoMudar: (m: string) => void }) {
  return (
    <div className="space-y-1">
      <Label htmlFor="motivo-da-revisao">Motivo</Label>
      <textarea
        id="motivo-da-revisao"
        className="block min-h-16 w-full rounded-md border bg-card p-2 text-sm"
        maxLength={500}
        value={valor}
        onChange={(e) => aoMudar(e.target.value)}
      />
      <p className="text-xs text-muted-foreground">
        De 5 a 500 caracteres. Fica gravado com a decisão.
      </p>
    </div>
  );
}

interface PropsDaConfirmacao {
  quantos: number;
  decisao: Decisao;
  enviando: boolean;
  aoConfirmar: () => void;
  aoVoltar: () => void;
}

function Confirmacao({ quantos, decisao, enviando, aoConfirmar, aoVoltar }: PropsDaConfirmacao) {
  return (
    <div className="space-y-2 text-sm">
      <p>
        {NOMES[decisao]} {quantos} registro(s)? A decisão fica gravada com o motivo e não pode ser
        apagada.
      </p>
      <div className="flex gap-2">
        <Button disabled={enviando} onClick={aoConfirmar}>
          {enviando ? "Gravando…" : `Confirmar: ${NOMES[decisao]}`}
        </Button>
        <Button variante="contorno" disabled={enviando} onClick={aoVoltar}>
          Voltar
        </Button>
      </div>
    </div>
  );
}
