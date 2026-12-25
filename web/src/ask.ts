import "@cell/app/visit";
import { mount } from "svelte";
import Ask from "./visit/Ask.svelte";

mount(Ask, { target: document.getElementById("app")! });
