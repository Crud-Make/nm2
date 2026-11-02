import { useState, type FormEvent, type ReactNode } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import { textoDoErro } from "../api/conteudos";
import { TIPOS, useBuscaContatos, useRegistrarIndicacao, type TipoIndicador } from "../api/origem";
import { daLista } from "../rotulos";
import { Janela } from "./janela";

type Escolhido = { id: string; nome: string };

function Achados(p: { busca: string; aoEscolher: (c: Escolhido) => void }) {
  const achados = useBuscaContatos(p.busca);
  if (p.busca.trim().length < 2 || !achados.data) return null;
  return (
    <ul className="rounded-lg border text-sm">
      {achados.data.itens.length === 0 && (
        <li className="px-3 py-2 text-muted-foreground">Nenhum contato encontrado.</li>
      )}
      {achados.data.itens.map((c) => (
        <li key={c.id}>
          <button
            type="button"
            className="w-full px-3 py-2 text-left hover:bg-muted"
            onClick={() => p.aoEscolher({ id: c.id, nome: c.nome })}
          >
            {c.nome}
          </button>
        </li>
      ))}
    </ul>
  );
}

// busca a partir de 2 caracteres, até 10 resultados (spec 037-A, item 6)
function EscolherContato(p: {
  id: string;
  rotulo: string;
  escolhido?: Escolhido;
  aoEscolher: (c?: Escolhido) => void;
}) {
  const [busca, setBusca] = useState("");
  if (p.escolhido) {
    return (
      <div className="space-y-1">
        <p className="text-sm font-medium">{p.rotulo}</p>
        <p className="flex items-center justify-between rounded-lg border px-3 py-2 text-sm">
          {p.escolhido.nome}
          <Button variante="contorno" className="h-6 px-2 text-xs" onClick={() => p.aoEscolher()}>
            Trocar
          </Button>
        </p>
      </div>
    );
  }
  return (
    <div className="space-y-1">
      <Label htmlFor={p.id}>{p.rotulo}</Label>
      <Input id={p.id} value={busca} onChange={(e) => setBusca(e.target.value)} />
      <Achados busca={busca} aoEscolher={p.aoEscolher} />
    </div>
  );
}

function Campo(p: { id: string; rotulo: string; children: ReactNode }) {
  return (
    <div className="space-y-1">
      <Label htmlFor={p.id}>{p.rotulo}</Label>
      {p.children}
    </div>
  );
}

function CampoTipo(p: { tipo: TipoIndicador; aoMudar: (t: TipoIndicador) => void }) {
  return (
    <Campo id="tipo-indicador" rotulo="Tipo de indicador">
      <select
        id="tipo-indicador"
        value={p.tipo}
        onChange={(e) => p.aoMudar(daLista(TIPOS, e.target.value, "cliente"))}
        className="h-10 w-full rounded-lg border border-input bg-card px-3 text-sm"
      >
        {Object.entries(TIPOS).map(([valor, rotulo]) => (
          <option key={valor} value={valor}>
            {rotulo}
          </option>
        ))}
      </select>
    </Campo>
  );
}

function useFormulario(aoFechar: () => void) {
  const [indicado, setIndicado] = useState<Escolhido>();
  const [indicador, setIndicador] = useState<Escolhido>();
  const [nome, setNome] = useState("");
  const [tipo, setTipo] = useState<TipoIndicador>("cliente");
  const [observacao, setObservacao] = useState("");
  // mesma chave só para o mesmo corpo; corpo mudado depois de erro é outro pedido
  const [tentativa, setTentativa] = useState<{ chave: string; corpo: string }>();
  const registrar = useRegistrarIndicacao();
  const pronto = indicado !== undefined && (indicador !== undefined || nome.trim() !== "");
  function enviar(e: FormEvent) {
    e.preventDefault();
    if (!indicado || !pronto) return;
    const quem = indicador ? { indicadorContatoId: indicador.id } : { indicadorNome: nome.trim() };
    const obs = observacao.trim() ? { observacao: observacao.trim() } : {};
    const nova = { indicadoContatoId: indicado.id, ...quem, tipoIndicador: tipo, ...obs };
    const corpo = JSON.stringify(nova);
    const chave = tentativa?.corpo === corpo ? tentativa.chave : crypto.randomUUID();
    setTentativa({ chave, corpo });
    registrar.mutate({ chave, nova }, { onSuccess: aoFechar });
  }
  return {
    ...{ indicado, setIndicado, indicador, setIndicador, nome, setNome, tipo, setTipo },
    ...{ observacao, setObservacao, registrar, pronto, enviar },
  };
}

function Rodape(p: { f: ReturnType<typeof useFormulario>; aoFechar: () => void }) {
  const { registrar } = p.f;
  return (
    <>
      <p className="text-xs text-muted-foreground">
        Este registro é interno. Ninguém é avisado, nada é enviado.
      </p>
      {registrar.isError && (
        <p role="alert" className="text-sm text-destructive">
          {textoDoErro(registrar.error, "Não foi possível registrar a indicação.")}
        </p>
      )}
      <div className="flex justify-end gap-2">
        <Button variante="contorno" onClick={p.aoFechar}>
          Cancelar
        </Button>
        <Button type="submit" disabled={!p.f.pronto || registrar.isPending}>
          {registrar.isPending ? "Registrando…" : "Registrar"}
        </Button>
      </div>
    </>
  );
}

function CamposLivres({ f }: { f: ReturnType<typeof useFormulario> }) {
  return (
    <>
      {!f.indicador && (
        <Campo id="indicador-nome" rotulo="Ou o nome de quem indicou">
          <Input
            id="indicador-nome"
            maxLength={120}
            placeholder="médico, sindicato, vizinho"
            value={f.nome}
            onChange={(e) => f.setNome(e.target.value)}
          />
        </Campo>
      )}
      <CampoTipo tipo={f.tipo} aoMudar={f.setTipo} />
      <Campo id="observacao-indicacao" rotulo="Observação (opcional)">
        <Input
          id="observacao-indicacao"
          maxLength={500}
          value={f.observacao}
          onChange={(e) => f.setObservacao(e.target.value)}
        />
      </Campo>
    </>
  );
}

export function RegistrarIndicacao({ aoFechar }: { aoFechar: () => void }) {
  const f = useFormulario(aoFechar);
  return (
    <Janela aoFechar={aoFechar}>
      <form
        aria-label="Registrar indicação"
        onSubmit={f.enviar}
        className="relative w-full max-w-md space-y-3 rounded-lg border bg-card p-4"
      >
        <h2 className="text-sm font-semibold">Registrar indicação</h2>
        <EscolherContato
          id="indicado"
          rotulo="Quem foi indicado"
          escolhido={f.indicado}
          aoEscolher={f.setIndicado}
        />
        <EscolherContato
          id="indicador"
          rotulo="Quem indicou (contato)"
          escolhido={f.indicador}
          aoEscolher={f.setIndicador}
        />
        <CamposLivres f={f} />
        <Rodape f={f} aoFechar={aoFechar} />
      </form>
    </Janela>
  );
}
