import { useState } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import {
  useCriarHabilidade,
  useDesativarHabilidade,
  useEditarHabilidade,
  type Habilidade,
} from "../api/habilidades";

const AREA =
  "w-full rounded-lg border border-input bg-card px-3 py-2 text-sm focus-visible:border-ring focus-visible:ring-2 focus-visible:ring-ring/30 focus-visible:outline-none";

interface Campos {
  prefixo: string;
  nome: string;
  texto: string;
  aoMudar: (nome: string, texto: string) => void;
}

function CamposDaOrientacao({ prefixo, nome, texto, aoMudar }: Campos) {
  return (
    <>
      <div className="space-y-1">
        <Label htmlFor={`${prefixo}-nome`}>Nome da orientação</Label>
        <Input
          id={`${prefixo}-nome`}
          maxLength={120}
          value={nome}
          onChange={(e) => aoMudar(e.target.value, texto)}
        />
      </div>
      <div className="space-y-1">
        <Label htmlFor={`${prefixo}-texto`}>Texto</Label>
        <textarea
          id={`${prefixo}-texto`}
          maxLength={4000}
          rows={3}
          className={AREA}
          value={texto}
          onChange={(e) => aoMudar(nome, e.target.value)}
        />
      </div>
    </>
  );
}

export function FormularioDeOrientacao() {
  const criar = useCriarHabilidade();
  const [nome, setNome] = useState("");
  const [texto, setTexto] = useState("");
  const pode = nome.trim() !== "" && texto.trim() !== "" && !criar.isPending;
  const enviar = () =>
    criar.mutate(
      { nome: nome.trim(), texto: texto.trim() },
      { onSuccess: () => (setNome(""), setTexto("")) },
    );
  return (
    <form
      className="max-w-2xl space-y-3"
      onSubmit={(evento) => {
        evento.preventDefault();
        if (pode) enviar();
      }}
    >
      <CamposDaOrientacao
        prefixo="nova-orientacao"
        nome={nome}
        texto={texto}
        aoMudar={(n, t) => (setNome(n), setTexto(t))}
      />
      <Button type="submit" disabled={!pode}>
        {criar.isPending ? "Gravando…" : "Criar orientação"}
      </Button>
      {criar.isError && (
        <p role="alert" className="text-sm text-destructive">
          Não foi possível criar a orientação. Tente de novo.
        </p>
      )}
    </form>
  );
}

export function LinhaDaOrientacao({ habilidade }: { habilidade: Habilidade }) {
  const [editando, setEditando] = useState(false);
  if (editando)
    return (
      <EdicaoDaOrientacao
        habilidade={habilidade}
        aoAcabar={() => setEditando(false)}
      />
    );
  return (
    <VistaDaOrientacao
      habilidade={habilidade}
      aoAcabar={() => setEditando(true)}
    />
  );
}

interface Linha {
  habilidade: Habilidade;
  aoAcabar: () => void;
}

function VistaDaOrientacao({ habilidade, aoAcabar: aoEditar }: Linha) {
  const desativar = useDesativarHabilidade();
  return (
    <li className="flex flex-wrap items-start gap-x-6 gap-y-1 py-3">
      <div className="min-w-0 flex-1">
        <p className="font-medium">
          {habilidade.nome}
          {!habilidade.ativa && (
            <span className="text-sm text-muted-foreground"> · desativada</span>
          )}
        </p>
        <p className="text-sm whitespace-pre-line text-muted-foreground">
          {habilidade.texto}
        </p>
      </div>
      <Button variante="contorno" className="h-8" onClick={aoEditar}>
        Editar
      </Button>
      {habilidade.ativa && (
        <Button
          variante="fantasma"
          className="h-8"
          aria-label={`Desativar ${habilidade.nome}`}
          disabled={desativar.isPending}
          onClick={() => desativar.mutate(habilidade.id)}
        >
          Desativar
        </Button>
      )}
      {desativar.isError && (
        <p role="alert" className="w-full text-sm text-destructive">
          Não foi possível desativar. Tente de novo.
        </p>
      )}
    </li>
  );
}

function EdicaoDaOrientacao({ habilidade, aoAcabar: aoFechar }: Linha) {
  const editar = useEditarHabilidade();
  const [nome, setNome] = useState(habilidade.nome);
  const [texto, setTexto] = useState(habilidade.texto);
  const [ativa, setAtiva] = useState(habilidade.ativa);
  const pode = nome.trim() !== "" && texto.trim() !== "" && !editar.isPending;
  const gravar = () =>
    editar.mutate(
      { id: habilidade.id, nome: nome.trim(), texto: texto.trim(), ativa },
      { onSuccess: aoFechar },
    );
  return (
    <li className="space-y-3 py-3">
      <CamposDaOrientacao
        prefixo={`orientacao-${habilidade.id}`}
        nome={nome}
        texto={texto}
        aoMudar={(n, t) => (setNome(n), setTexto(t))}
      />
      <CampoAtiva valor={ativa} aoMudar={setAtiva} />
      <div className="flex gap-2">
        <Button disabled={!pode} onClick={gravar}>
          {editar.isPending ? "Gravando…" : "Gravar"}
        </Button>
        <Button variante="fantasma" onClick={aoFechar}>
          Cancelar
        </Button>
      </div>
      {editar.isError && (
        <p role="alert" className="text-sm text-destructive">
          Não foi possível gravar. Tente de novo.
        </p>
      )}
    </li>
  );
}

function CampoAtiva({
  valor,
  aoMudar,
}: {
  valor: boolean;
  aoMudar: (v: boolean) => void;
}) {
  return (
    <label className="flex items-center gap-2 text-sm">
      <input
        type="checkbox"
        checked={valor}
        onChange={(e) => aoMudar(e.target.checked)}
      />
      Ativa (entra nas gerações)
    </label>
  );
}
