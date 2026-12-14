import { useState, type FormEvent } from "react";

import { ErroDaApi } from "@/api/erro";
import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import { useCriarModelo } from "../api/barema";
import { useAreas } from "../api/clientes";
import { SELECAO } from "./filtros-da-carteira";
import { Icone } from "./icones";

const ROTULO = "text-xs text-muted-foreground";

// formulário "Novo barema" do BaremaManagerModal do NM ONE; mesmas mensagens
function useEnvio(aoFechar: () => void) {
  const criar = useCriarModelo();
  const [erro, setErro] = useState<string>();
  const enviar = (evento: FormEvent<HTMLFormElement>) => {
    evento.preventDefault();
    const dados = new FormData(evento.currentTarget);
    const texto = (campo: string) => String(dados.get(campo) ?? "").trim();
    const nome = texto("nome");
    const itens = texto("itens")
      .split("\n")
      .map((l) => l.trim())
      .filter(Boolean);
    if (nome === "") return setErro("Dê um nome ao barema");
    if (itens.length === 0) return setErro("Adicione ao menos um item");
    setErro(undefined);
    const tipo = texto("tipoDemanda");
    criar.mutate(
      {
        nome,
        itens,
        area: texto("area") || undefined,
        tipoDemanda: tipo === "" ? undefined : tipo,
      },
      {
        onSuccess: aoFechar,
        onError: (e) =>
          setErro(
            e instanceof ErroDaApi && e.status === 403
              ? "Só o administrador cria baremas."
              : "Erro ao criar barema. Tente de novo.",
          ),
      },
    );
  };
  return { enviar, erro, pendente: criar.isPending };
}

export function NovoModeloBarema({ aoFechar }: { aoFechar: () => void }) {
  const { enviar, erro, pendente } = useEnvio(aoFechar);
  return (
    <form
      onSubmit={enviar}
      aria-label="Novo barema"
      className="space-y-3 rounded-lg border p-3"
    >
      <CamposDoModelo />
      {erro !== undefined && (
        <p role="alert" className="text-sm text-destructive">
          {erro}
        </p>
      )}
      <div className="flex justify-end gap-2">
        <Button variante="contorno" className="h-8" onClick={aoFechar}>
          Cancelar
        </Button>
        <Button type="submit" className="h-8" disabled={pendente}>
          <Icone nome="mais" classe="size-3.5" /> Criar barema
        </Button>
      </div>
    </form>
  );
}

function CamposDoModelo() {
  const { data: areas = [] } = useAreas();
  return (
    <>
      <div className="grid gap-3 sm:grid-cols-2">
        <label className="space-y-1.5">
          <span className={ROTULO}>Nome do barema *</span>
          <Input name="nome" placeholder="Ex: Revisão de Benefício" />
        </label>
        <label className="space-y-1.5">
          <span className={ROTULO}>Área jurídica</span>
          <select name="area" defaultValue="" className={SELECAO}>
            <option value="">Opcional...</option>
            {areas.map((a) => (
              <option key={a.chave} value={a.chave}>
                {a.rotulo}
              </option>
            ))}
          </select>
        </label>
      </div>
      <label className="block space-y-1.5">
        <span className={ROTULO}>Tipo de demanda</span>
        <Input
          name="tipoDemanda"
          placeholder="Ex: Revisão de Benefício por Tempo de Contribuição"
        />
      </label>
      <label className="block space-y-1.5">
        <span className={ROTULO}>Itens do checklist (um por linha) *</span>
        <textarea
          name="itens"
          placeholder={"CNIS\nCarta de concessão\nDocumentos do período"}
          className="min-h-[90px] w-full rounded-lg border border-input bg-card px-3 py-2 text-sm focus-visible:ring-2 focus-visible:ring-ring/30 focus-visible:outline-none"
        />
      </label>
    </>
  );
}
