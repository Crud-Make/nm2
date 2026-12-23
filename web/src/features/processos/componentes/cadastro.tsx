import { useState, type FormEvent } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import { useCadastrar } from "../api/processos";
import { DIGITOS_DO_CNJ, mascararCnj, mensagemDoErro, soDigitos } from "../formatacao";
import { BuscaDeContato } from "./busca-de-contato";
import { CamposDoProcesso, useCamposDoProcesso } from "./campos-do-processo";
import { AcoesDoFormulario, ErroDoFormulario } from "./formulario";

interface Props {
  aoCadastrar: (id: string, jaExistia: boolean) => void;
  aoCancelar: () => void;
}

function useRascunho(aoCadastrar: Props["aoCadastrar"]) {
  const [numero, setNumero] = useState("");
  const [cliente, setCliente] = useState<{ id: string; nome: string }>();
  const campos = useCamposDoProcesso();
  const cadastrar = useCadastrar();
  function salvar(evento: FormEvent) {
    evento.preventDefault();
    cadastrar.mutate(
      { numeroCnj: soDigitos(numero), contatoId: cliente?.id, ...campos.corpo },
      { onSuccess: ({ processo, jaExistia }) => aoCadastrar(processo.id, jaExistia) },
    );
  }
  return { numero, setNumero, cliente, setCliente, campos, cadastrar, salvar };
}

export function CadastroDeProcesso({ aoCadastrar, aoCancelar }: Props) {
  const { numero, setNumero, cliente, setCliente, campos, cadastrar, salvar } =
    useRascunho(aoCadastrar);
  const completo = soDigitos(numero).length === DIGITOS_DO_CNJ;
  // 400 no cadastro é o número (dígito verificador); fica embaixo do campo
  const erroNoNumero = cadastrar.error !== null && ehStatus(cadastrar.error, 400);
  return (
    <form
      onSubmit={salvar}
      aria-label="Cadastrar processo"
      className="h-full space-y-3 overflow-y-auto p-4"
    >
      <h2 className="text-base font-semibold">Cadastrar processo</h2>
      <CampoNumero
        valor={numero}
        aoMudar={setNumero}
        erro={erroNoNumero ? cadastrar.error : null}
      />
      <CampoCliente cliente={cliente} aoMudar={setCliente} />
      <CamposDoProcesso campos={campos} />
      <ErroDoFormulario
        erro={erroNoNumero ? null : cadastrar.error}
        padrao="Não foi possível cadastrar o processo. Tente de novo."
      />
      <AcoesDoFormulario
        rotulo="Cadastrar processo"
        rotuloSalvando="Cadastrando…"
        salvando={cadastrar.isPending}
        desabilitado={!completo}
        aoCancelar={aoCancelar}
      />
    </form>
  );
}

function CampoNumero(p: { valor: string; aoMudar: (v: string) => void; erro: Error | null }) {
  return (
    <div className="max-w-sm space-y-1">
      <Label htmlFor="cadastro-numero">Número do processo</Label>
      <Input
        id="cadastro-numero"
        inputMode="numeric"
        autoComplete="off"
        placeholder="0000000-00.0000.0.00.0000"
        className="tabular-nums"
        value={p.valor}
        aria-invalid={p.erro !== null}
        aria-describedby={p.erro === null ? undefined : "cadastro-numero-erro"}
        onChange={(e) => p.aoMudar(mascararCnj(e.target.value))}
      />
      {p.erro !== null && (
        <p id="cadastro-numero-erro" role="alert" className="text-sm text-destructive">
          {mensagemDoErro(p.erro, "Número inválido. Confira os 20 dígitos.")}
        </p>
      )}
    </div>
  );
}

function CampoCliente(p: {
  cliente?: { id: string; nome: string };
  aoMudar: (c?: { id: string; nome: string }) => void;
}) {
  if (p.cliente !== undefined) {
    return (
      <div className="flex max-w-sm items-center justify-between gap-2 text-sm">
        <span>
          Cliente: <strong>{p.cliente.nome}</strong>
        </span>
        <Button variante="contorno" className="h-8" onClick={() => p.aoMudar(undefined)}>
          Trocar cliente
        </Button>
      </div>
    );
  }
  return (
    <div className="max-w-sm space-y-1">
      <Label htmlFor="cadastro-cliente">Cliente (opcional)</Label>
      <BuscaDeContato id="cadastro-cliente" aoEscolher={p.aoMudar} />
    </div>
  );
}
