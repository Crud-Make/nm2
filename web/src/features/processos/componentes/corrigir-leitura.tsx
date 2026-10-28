import { useState, type FormEvent } from "react";

import { Label } from "@/ui/label";

import { useCorrigirLeitura } from "../api/linha-do-tempo";
import { TIPOS } from "../formatacao";
import type { Movimentacao, TipoDeMovimentacao } from "../tipos";
import { AREA_DE_TEXTO, SELECAO } from "./estilo";
import { AcoesDoFormulario, ErroDoFormulario } from "./formulario";

interface Props {
  movimentacao: Movimentacao;
  aoFechar: () => void;
}

function useRascunho({ movimentacao: m, aoFechar }: Props) {
  const [tipo, setTipo] = useState<TipoDeMovimentacao | "">(m.leitura?.tipo ?? "");
  const [resumoEquipe, setResumoEquipe] = useState(m.leitura?.resumoEquipe ?? "");
  const [resumoCliente, setResumoCliente] = useState(m.leitura?.resumoCliente ?? "");
  const corrigir = useCorrigirLeitura(m.id);
  function salvar(evento: FormEvent) {
    evento.preventDefault();
    if (tipo === "") return;
    corrigir.mutate(
      { tipo, resumoEquipe: resumoEquipe.trim(), resumoCliente: resumoCliente.trim() },
      { onSuccess: aoFechar },
    );
  }
  const completo = tipo !== "" && resumoEquipe.trim() !== "" && resumoCliente.trim() !== "";
  return {
    tipo,
    setTipo,
    resumoEquipe,
    setResumoEquipe,
    resumoCliente,
    setResumoCliente,
    corrigir,
    salvar,
    completo,
  };
}

// a correção da equipe vence: nova leitura do agente não sobrescreve (cenário 29)
export function CorrigirLeitura(props: Props) {
  const { movimentacao: m, aoFechar } = props;
  const r = useRascunho(props);
  const id = `leitura-${m.id}`;
  return (
    <form onSubmit={r.salvar} aria-label="Corrigir leitura" className="space-y-3">
      <CampoTipo id={`${id}-tipo`} valor={r.tipo} aoMudar={r.setTipo} />
      <CampoTexto
        id={`${id}-equipe`}
        rotulo="Resumo para a equipe"
        maximo={2000}
        valor={r.resumoEquipe}
        aoMudar={r.setResumoEquipe}
      />
      <CampoTexto
        id={`${id}-cliente`}
        rotulo="Resumo para o cliente (sem prazo, resultado ou chance)"
        maximo={1000}
        valor={r.resumoCliente}
        aoMudar={r.setResumoCliente}
      />
      <ErroDoFormulario
        erro={r.corrigir.error}
        padrao="Não foi possível salvar a leitura. Tente de novo."
      />
      <AcoesDoFormulario
        rotulo="Salvar leitura"
        salvando={r.corrigir.isPending}
        desabilitado={!r.completo}
        aoCancelar={aoFechar}
      />
    </form>
  );
}

function CampoTipo(p: {
  id: string;
  valor: TipoDeMovimentacao | "";
  aoMudar: (t: TipoDeMovimentacao) => void;
}) {
  return (
    <div className="max-w-60 space-y-1">
      <Label htmlFor={p.id}>Tipo</Label>
      <select
        id={p.id}
        className={SELECAO}
        value={p.valor}
        onChange={(e) => {
          const achado = TIPOS.find(([t]) => t === e.target.value);
          if (achado !== undefined) p.aoMudar(achado[0]);
        }}
      >
        <option value="" disabled>
          Escolha o tipo
        </option>
        {TIPOS.map(([valor, rotulo]) => (
          <option key={valor} value={valor}>
            {rotulo}
          </option>
        ))}
      </select>
    </div>
  );
}

interface CampoTextoProps {
  id: string;
  rotulo: string;
  maximo: number;
  valor: string;
  aoMudar: (v: string) => void;
}

function CampoTexto(p: CampoTextoProps) {
  return (
    <div className="space-y-1">
      <Label htmlFor={p.id}>{p.rotulo}</Label>
      <textarea
        id={p.id}
        rows={3}
        maxLength={p.maximo}
        className={AREA_DE_TEXTO}
        value={p.valor}
        onChange={(e) => p.aoMudar(e.target.value)}
      />
    </div>
  );
}
