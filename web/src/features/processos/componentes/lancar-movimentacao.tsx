import { useState, type FormEvent } from "react";

import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import { useLancarMovimentacao } from "../api/linha-do-tempo";
import { hojeEmSaoPaulo } from "../formatacao";
import { AREA_DE_TEXTO } from "./estilo";
import { AcoesDoFormulario, ErroDoFormulario } from "./formulario";

const MINIMO = 3;
const MAXIMO = 10000;

function useRascunho(processoId: string, aoFechar: () => void) {
  const [data, setData] = useState(hojeEmSaoPaulo);
  const [texto, setTexto] = useState("");
  const lancar = useLancarMovimentacao(processoId);
  function salvar(evento: FormEvent) {
    evento.preventDefault();
    lancar.mutate({ dataMovimento: data, texto: texto.trim() }, { onSuccess: aoFechar });
  }
  const completo = data !== "" && texto.trim().length >= MINIMO;
  return { data, setData, texto, setTexto, lancar, salvar, completo };
}

export function LancarMovimentacao(p: { processoId: string; aoFechar: () => void }) {
  const r = useRascunho(p.processoId, p.aoFechar);
  return (
    <form onSubmit={r.salvar} aria-label="Lançar movimentação" className="space-y-2 border-y py-3">
      <CampoData valor={r.data} aoMudar={r.setData} />
      <div className="space-y-1">
        <Label htmlFor="lancar-texto">Texto</Label>
        <textarea
          id="lancar-texto"
          rows={5}
          maxLength={MAXIMO}
          className={AREA_DE_TEXTO}
          placeholder="Cole o andamento como saiu no tribunal"
          value={r.texto}
          onChange={(e) => r.setTexto(e.target.value)}
        />
      </div>
      <ErroDoFormulario
        erro={r.lancar.error}
        padrao="Não foi possível lançar a movimentação. Tente de novo."
      />
      <AcoesDoFormulario
        rotulo="Lançar movimentação"
        rotuloSalvando="Lançando…"
        salvando={r.lancar.isPending}
        desabilitado={!r.completo}
        aoCancelar={p.aoFechar}
      />
    </form>
  );
}

function CampoData(p: { valor: string; aoMudar: (v: string) => void }) {
  return (
    <div className="max-w-48 space-y-1">
      <Label htmlFor="lancar-data">Data da movimentação</Label>
      <Input
        id="lancar-data"
        type="date"
        max={hojeEmSaoPaulo()}
        value={p.valor}
        onChange={(e) => p.aoMudar(e.target.value)}
      />
    </div>
  );
}
