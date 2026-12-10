import { cn } from "cn";
import { useId, useState, type FormEvent } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";

import type { AcaoDaConsulta, useResponderConsulta } from "../../api/consultas";
import { ROTULO_DA_ACAO } from "../../regras/consulta";

const LIMITE = 4000;
const ACOES: AcaoDaConsulta[] = ["resolvi", "preciso_do_cliente", "assumir"];

// o texto vai para o agente levar ao cliente; o rótulo diz o que escrever em cada caso
const ROTULO_DO_TEXTO: Record<AcaoDaConsulta, string> = {
  resolvi: "O que dizer ao cliente",
  preciso_do_cliente: "O que perguntar ao cliente",
  assumir: "Por que assumir a conversa",
};

interface Props {
  consultaId: string;
  responder: ReturnType<typeof useResponderConsulta>;
}

// nenhuma resposta vem marcada (no nm-connect "Concluí" vinha pré-selecionado); texto de 1 a 4000 (cenário 5)
export function RespostaDaConsulta({ consultaId, responder }: Props) {
  const [acao, setAcao] = useState<AcaoDaConsulta>();
  const [texto, setTexto] = useState("");
  const limpo = texto.trim();
  const sobra = LIMITE - [...limpo].length;
  const pronto = acao !== undefined && limpo !== "" && sobra >= 0;
  const enviar = (evento: FormEvent) => {
    evento.preventDefault();
    if (pronto) responder.mutate({ consultaId, acao, texto: limpo });
  };
  return (
    <form
      onSubmit={enviar}
      aria-label="Responder a consulta"
      className="space-y-2"
    >
      <EscolhaDaAcao
        acao={acao}
        desativado={responder.isPending}
        aoEscolher={setAcao}
      />
      {/* o campo e o envio só aparecem depois da escolha: a faixa ocupa pouco enquanto ninguém responde */}
      {acao !== undefined && (
        <>
          <CampoDaResposta
            rotulo={ROTULO_DO_TEXTO[acao]}
            texto={texto}
            sobra={sobra}
            aoMudar={setTexto}
            erro={responder.isError && !ehStatus(responder.error, 409)}
          />
          <div className="flex justify-end">
            <Button
              type="submit"
              className="h-8"
              disabled={!pronto || responder.isPending}
            >
              {responder.isPending ? "Enviando…" : "Enviar resposta"}
            </Button>
          </div>
        </>
      )}
    </form>
  );
}

interface EscolhaProps {
  acao: AcaoDaConsulta | undefined;
  desativado: boolean;
  aoEscolher: (acao: AcaoDaConsulta) => void;
}

function EscolhaDaAcao({ acao, desativado, aoEscolher }: EscolhaProps) {
  const nome = useId();
  return (
    <fieldset disabled={desativado} className="flex flex-wrap gap-1.5">
      <legend className="sr-only">Resposta da equipe</legend>
      {ACOES.map((opcao) => (
        <label
          key={opcao}
          className={cn(
            "inline-flex h-8 cursor-pointer items-center rounded-lg px-3 text-[13px] ring-1 ring-inset has-[:focus-visible]:ring-2 has-[:focus-visible]:ring-ring",
            acao === opcao
              ? "bg-canal-acento-suave font-semibold text-canal-acento-texto ring-transparent"
              : "font-medium text-texto-2 ring-border hover:bg-pairar",
          )}
        >
          <input
            type="radio"
            name={nome}
            value={opcao}
            checked={acao === opcao}
            onChange={() => aoEscolher(opcao)}
            className="sr-only"
          />
          {ROTULO_DA_ACAO[opcao]}
        </label>
      ))}
    </fieldset>
  );
}

interface CampoProps {
  rotulo: string;
  texto: string;
  sobra: number;
  aoMudar: (texto: string) => void;
  erro: boolean;
}

function CampoDaResposta({ rotulo, texto, sobra, aoMudar, erro }: CampoProps) {
  const id = useId();
  return (
    <div className="space-y-1">
      <label htmlFor={id} className="text-xs font-medium text-texto-2">
        {rotulo}
      </label>
      <textarea
        id={id}
        value={texto}
        rows={3}
        autoFocus
        aria-invalid={erro || sobra < 0}
        onChange={(evento) => aoMudar(evento.target.value)}
        className="w-full resize-y rounded-lg border border-input bg-card px-3 py-2 text-sm focus-visible:border-ring focus-visible:ring-2 focus-visible:ring-ring/30 focus-visible:outline-none aria-invalid:border-destructive"
      />
      {sobra < 0 && (
        <p
          role="status"
          className="text-xs font-medium text-destructive tabular-nums"
        >
          {-sobra} caracteres acima do limite de {LIMITE}
        </p>
      )}
      {erro && (
        <p role="alert" className="text-xs text-destructive">
          Não foi possível enviar a resposta. Tente de novo.
        </p>
      )}
    </div>
  );
}
