-- {{mark}}
-- It's rewritten when Riposte changes it, so put your own things into init.lua.

local riposte = {{riposte}}

-- Rex doesn't know what your shell sets up.
local env = {{env}}

-- ask runs Riposte and returns its answer. A problem ends the action, and Rex shows it.
local function ask(...)
  local result, err = rex.exec({ riposte, "palette", ... }, { env = env, timeout = 30 })
  if result == nil then error("Riposte didn't start: " .. err, 0) end
  local answer = result.ok and rex.json.decode(result.stdout)
  if not answer then error(result.stderr ~= "" and result.stderr or "Riposte didn't answer", 0) end
  return answer
end

rex.action{
  name     = "riposte",
  title    = "Pull requests that need you",
  category = "Riposte",
  keywords = "riposte github pr review merge",
  run      = function()
    local chosen = rex.ui.pick(ask("list"))
    if chosen == nil then return end
    local step = ask("choose", chosen)
    if step.command then
      local _, err = rex.session.new_window{
        layout = rex.layout.block{
          flavor  = "com.superlogical.terminal.shell",
          options = { command = step.command },
        },
      }
      if err ~= nil then error(err, 0) end
      return
    end
    rex.client.queue(step.action, step.args)
  end,
}
