import type { FormEvent } from "react";
import { useState } from "react";

import { Button } from "@/ui/button";

import { mensagemDoErro, useCreateRecebimento } from "../api/recebimentos";
import { useEquipe } from "../api/busca";
import { FORMULARIO_VAZIO, corpoDe, type Formulario } from "../formulario";
import { CamposAdministrativos } from "./campos-administrativos";
import { CamposJudiciais } from "./campos-judiciais";
import { Campo, CampoTexto, SELETOR, TEXTO } from "./campo";
import { EscolhaDoCliente } from "./escolha-do-cliente";

const FALHA = "Não foi possível cadastrar. Tente de novo.";

export function NovoRecebimento({ aoFechar }: { aoFechar: () => void }) {
  const form = useFormulario(aoFechar);
  return (
    <div className="fixed inset-0 z-50 grid place-items-center bg-black/40 p-4">
      <form
        role="dialog"
        aria-modal="true"
        aria-labelledby="titulo-novo-recebimento"
        className="flex max-h-full w-full max-w-2xl flex-col gap-3 overflow-y-auto rounded-lg border bg-background p-4"
        onSubmit={form.enviar}
      >
        <h2 id="titulo-novo-recebimento" className="text-base font-semibold">
          Novo recebimento previdenciário
        </h2>
        <EscolhaDoTipo
          tipo={form.formulario.tipo}
          aoEscolher={(tipo) => form.mudar({ tipo })}
        />
        <EscolhaDoCliente
          cliente={form.formulario.cliente}
          aoEscolher={(cliente) => form.mudar({ cliente })}
        />
        <CamposDoTipo formulario={form.formulario} aoMudar={form.mudar} />
        <CamposComuns formulario={form.formulario} aoMudar={form.mudar} />
        <Rodape erro={form.erro} enviando={form.enviando} aoFechar={aoFechar} />
      </form>
    </div>
  );
}

function useFormulario(aoFechar: () => void) {
  const [chave] = useState(() => crypto.randomUUID());
  const [formulario, setFormulario] = useState(FORMULARIO_VAZIO);
  const [aviso, setAviso] = useState<string>();
  const criar = useCreateRecebimento();
  const mudar = (parte: Partial<Formulario>) => {
    setAviso(undefined);
    setFormulario((atual) => ({ ...atual, ...parte }));
  };
  const enviar = (evento: FormEvent) => {
    evento.preventDefault();
    const corpo = corpoDe(formulario);
    if (corpo === null) {
      setAviso("Selecione o cliente.");
      return;
    }
    setAviso(undefined);
    criar.mutate({ corpo, chave }, { onSuccess: aoFechar });
  };
  const erroApi = criar.isError
    ? mensagemDoErro(criar.error, FALHA)
    : undefined;
  return {
    formulario,
    mudar,
    enviar,
    erro: aviso ?? erroApi,
    enviando: criar.isPending,
  };
}

function CamposDoTipo(p: {
  formulario: Formulario;
  aoMudar: (parte: Partial<Formulario>) => void;
}) {
  if (p.formulario.tipo === "administrativo") {
    return (
      <CamposAdministrativos formulario={p.formulario} aoMudar={p.aoMudar} />
    );
  }
  return <CamposJudiciais formulario={p.formulario} aoMudar={p.aoMudar} />;
}

function EscolhaDoTipo(p: {
  tipo: Formulario["tipo"];
  aoEscolher: (tipo: Formulario["tipo"]) => void;
}) {
  return (
    <div className="flex gap-2">
      <Button
        type="button"
        variante={p.tipo === "administrativo" ? "padrao" : "contorno"}
        onClick={() => p.aoEscolher("administrativo")}
      >
        Administrativo (INSS)
      </Button>
      <Button
        type="button"
        variante={p.tipo === "judicial" ? "padrao" : "contorno"}
        onClick={() => p.aoEscolher("judicial")}
      >
        Judicial (RPV/Precatório)
      </Button>
    </div>
  );
}

function CamposComuns(p: {
  formulario: Formulario;
  aoMudar: (parte: Partial<Formulario>) => void;
}) {
  return (
    <div className="grid gap-3 sm:grid-cols-2">
      <Responsavel
        id={p.formulario.responsavelId}
        aoMudar={(responsavelId) => p.aoMudar({ responsavelId })}
      />
      <CampoTexto
        id="rec-situacao"
        rotulo="Situação atual"
        valor={p.formulario.situacaoAtual}
        placeholder="Ex.: aguardando homologação"
        aoMudar={(situacaoAtual) => p.aoMudar({ situacaoAtual })}
      />
      <div className="sm:col-span-2">
        <Campo id="rec-observacoes" rotulo="Observações">
          <textarea
            id="rec-observacoes"
            className={TEXTO}
            value={p.formulario.observacoes}
            onChange={(evento) =>
              p.aoMudar({ observacoes: evento.target.value })
            }
          />
        </Campo>
      </div>
    </div>
  );
}

function Responsavel(p: { id: string; aoMudar: (id: string) => void }) {
  const equipe = useEquipe();
  return (
    <Campo id="rec-responsavel" rotulo="Colaborador responsável">
      <select
        id="rec-responsavel"
        className={SELETOR}
        value={p.id}
        onChange={(evento) => p.aoMudar(evento.target.value)}
      >
        <option value="">Selecionar...</option>
        {(equipe.data ?? []).map((pessoa) => (
          <option key={pessoa.id} value={pessoa.id}>
            {pessoa.nome}
          </option>
        ))}
      </select>
    </Campo>
  );
}

function Rodape(p: { erro?: string; enviando: boolean; aoFechar: () => void }) {
  return (
    <>
      {p.erro !== undefined && (
        <p role="alert" className="text-sm text-destructive">
          {p.erro}
        </p>
      )}
      <div className="flex justify-end gap-2">
        <Button variante="contorno" onClick={p.aoFechar} disabled={p.enviando}>
          Fechar
        </Button>
        <Button type="submit" disabled={p.enviando}>
          {p.enviando ? "Salvando..." : "Cadastrar"}
        </Button>
      </div>
    </>
  );
}
