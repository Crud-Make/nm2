import { useState } from "react";

import { Button } from "@/ui/button";
import { EstadoErro } from "@/ui/estado";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import { MAXIMO_DE_JULGADOS, useBuscarJurisprudencia, type Julgado } from "../api/jurisprudencia";

interface Props {
  escolhidos: Julgado[];
  aoMudar: (julgados: Julgado[]) => void;
  documentoIds: string[];
  sigilosa: boolean;
}

// a IA busca nos sites dos tribunais e extrai os julgados; só os marcados entram como fonte (spec 066-A)
export function JurisprudenciaDoPedido({ escolhidos, aoMudar, documentoIds, sigilosa }: Props) {
  const [tema, setTema] = useState("");
  const busca = useBuscarJurisprudencia();
  const marcado = (j: Julgado) => escolhidos.some((e) => e.link === j.link);
  const alternar = (j: Julgado, marcar: boolean) =>
    aoMudar(marcar ? [...escolhidos, j] : escolhidos.filter((e) => e.link !== j.link));
  const buscar = () => busca.mutate({ tema: tema.trim(), documentoIds, sigilosa });
  const achados = [...escolhidos, ...(busca.data ?? []).filter((j) => !marcado(j))];
  return (
    <fieldset className="space-y-2">
      <legend className="text-sm font-medium">Jurisprudência</legend>
      {sigilosa ? (
        <p className="text-sm text-muted-foreground">
          Processo em segredo de justiça não vai para pesquisa externa.
        </p>
      ) : (
        <form
          className="flex flex-wrap items-end gap-2"
          onSubmit={(e) => {
            e.preventDefault();
            buscar();
          }}
        >
          <div className="min-w-48 flex-1 space-y-1">
            <Label htmlFor="tema-juris">Tema</Label>
            <Input
              id="tema-juris"
              value={tema}
              maxLength={500}
              onChange={(e) => setTema(e.target.value)}
            />
          </div>
          <Button
            type="submit"
            variante="contorno"
            disabled={tema.trim().length < 3 || busca.isPending}
          >
            {busca.isPending ? "Buscando nos tribunais…" : "Buscar"}
          </Button>
        </form>
      )}
      {busca.isError && <EstadoErro mensagem={busca.error.message} aoTentar={buscar} />}
      {busca.isSuccess && busca.data.length === 0 && (
        <p className="text-sm text-muted-foreground">
          Nenhum julgado achado nos sites dos tribunais.
        </p>
      )}
      {achados.map((j) => (
        <label key={j.link} className="flex items-start gap-2 text-sm">
          <input
            type="checkbox"
            className="mt-1"
            checked={marcado(j)}
            disabled={!marcado(j) && escolhidos.length >= MAXIMO_DE_JULGADOS}
            onChange={(e) => alternar(j, e.target.checked)}
          />
          <span>
            <a
              href={j.link}
              target="_blank"
              rel="noopener noreferrer"
              className="font-medium underline underline-offset-2"
            >
              {j.tribunal} · {j.numero}
            </a>
            {j.data !== undefined && j.data !== "" && (
              <span className="text-muted-foreground"> · {j.data}</span>
            )}
            <span className="block text-muted-foreground">{j.ementa}</span>
          </span>
        </label>
      ))}
    </fieldset>
  );
}
