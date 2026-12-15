/**
 * Runs the shared session-start hook in ~/.agents/hooks, so Pi behaves like
 * the other harnesses: the project's personal instructions go into every run.
 *
 * All logic lives in the hook script. This file only translates Pi's event.
 */

import { spawn } from "node:child_process";
import { homedir } from "node:os";
import { join } from "node:path";
import type { ExtensionAPI } from "@earendil-works/pi-coding-agent";

const HOOKS_DIR = join(homedir(), ".agents", "hooks");

interface HookResult {
	code: number | null;
	stdout: string;
	stderr: string;
}

function runHook(name: string, cwd: string, sessionId: string): Promise<HookResult> {
	return new Promise((resolve, reject) => {
		const child = spawn(join(HOOKS_DIR, name), { stdio: ["pipe", "pipe", "pipe"] });
		let stdout = "";
		let stderr = "";
		child.stdout.on("data", (chunk) => {
			stdout += chunk;
		});
		child.stderr.on("data", (chunk) => {
			stderr += chunk;
		});
		child.on("error", reject);
		child.on("close", (code) => resolve({ code, stdout, stderr }));
		child.stdin.end(JSON.stringify({ cwd, session_id: sessionId }));
	});
}

export default function agentHooks(pi: ExtensionAPI) {
	pi.on("before_agent_start", async (event, ctx) => {
		const result = await runHook("session-start", ctx.cwd, ctx.sessionManager.getSessionId());
		if (result.code !== 0) {
			throw new Error(`session-start hook failed: ${result.stderr.trim()}`);
		}

		const instructions = result.stdout.trim();
		if (instructions) {
			event.systemPromptOptions.sections.project_overlay = instructions;
		} else {
			delete event.systemPromptOptions.sections.project_overlay;
		}
	});
}
