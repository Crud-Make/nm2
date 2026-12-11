import { useState } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import { detalheDoErro } from "../api/problema";
import { useAreasDaTese, useSalvarTese, type TeseMinuta } from "../api/teses";

const CAMPO =
  "w-full rounded-lg border border-input bg-card px-3 py-2 text-sm focus-visible:border-ring focus-visible:ring-2 focus-visible:ring-ring/30 focus-visible:outline-none";

export function mensagemDaTese(erro: unknown, acao = "salvar"): string {
  if (ehStatus(erro, 403))
    return "Só quem criou a tese, ou o gestor, pode mudar.";
  if (ehStatus(erro, 404)) return "Esta tese foi apagada. Volte à lista.";
  if (ehStatus(erro, 422))
    return detalheDoErro(erro) ?? "Confira título, área e texto.";
  return `Não foi possível ${acao} a tese. Tente de novo.`;
}

interface Props {
  // sem tese cria; com tese edita; texto inicial vem do trecho selecionado na minuta
  tese?: TeseMinuta;
  textoInicial?: string;
  aoTerminar: () => void;
}

export function FormularioDaTese({ tese, textoInicial, aoTerminar }: Props) {
  const salvar = useSalvarTese();
  const areas = useAreasDaTese();
  const [titulo, setTitulo] = useState(tese?.titulo ?? "");
  const [area, setArea] = useState(tese?.area ?? "");
  const [texto, setTexto] = useState(tese?.texto ?? textoInicial ?? "");
  const [fundamentos, setFundamentos] = useState(tese?.fundamentos ?? "");
  const pode =
    titulo.trim() !== "" &&
    area !== "" &&
    texto.trim() !== "" &&
    !salvar.isPending;
  return (
    <form
      className="max-w-2xl space-y-3"
      onSubmit={(e) => {
        e.preventDefault();
        if (!pode) return;
        const entrada = {
          titulo: titulo.trim(),
          area,
          texto: texto.trim(),
          fundamentos: fundamentos.trim(),
        };
        salvar.mutate({ id: tese?.id, entrada }, { onSuccess: aoTerminar });
      }}
    >
      <div className="space-y-1">
        <Label htmlFor="titulo-da-tese">Título</Label>
        <Input
          id="titulo-da-tese"
          maxLength={200}
          value={titulo}
          onChange={(e) => setTitulo(e.target.value)}
        />
      </div>
      <div className="space-y-1">
        <Label htmlFor="area-da-tese">Área</Label>
        <select
          id="area-da-tese"
          className={CAMPO}
          value={area}
          onChange={(e) => setArea(e.target.value)}
        >
          <option value="">
            {areas.isPending ? "Lendo as áreas…" : "Escolha a área"}
          </option>
          {(areas.data ?? []).map((o) => (
            <option key={o.chave} value={o.chave}>
              {o.rotulo}
            </option>
          ))}
        </select>
      </div>
      <div className="space-y-1">
        <Label htmlFor="texto-da-tese">Texto</Label>
        <textarea
          id="texto-da-tese"
          maxLength={20000}
          rows={8}
          className={CAMPO}
          value={texto}
          onChange={(e) => setTexto(e.target.value)}
        />
      </div>
      <div className="space-y-1">
        <Label htmlFor="fundamentos-da-tese">
          Fundamentos (lei, súmula, julgados)
        </Label>
        <textarea
          id="fundamentos-da-tese"
          maxLength={4000}
          rows={3}
          className={CAMPO}
          value={fundamentos}
          onChange={(e) => setFundamentos(e.target.value)}
        />
      </div>
      {salvar.isError && (
        <p role="alert" className="text-sm text-destructive">
          {mensagemDaTese(salvar.error)}
        </p>
      )}
      <div className="flex gap-2">
        <Button type="submit" disabled={!pode}>
          {salvar.isPending ? "Salvando…" : "Salvar tese"}
        </Button>
        <Button variante="fantasma" onClick={aoTerminar}>
          Cancelar
        </Button>
      </div>
    </form>
  );
}
