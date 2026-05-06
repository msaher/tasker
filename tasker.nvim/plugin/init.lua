local function cmd(data)
    local argv = {vim.o.shell, vim.o.shellcmdflag}
    argv[#argv+1] = "tasker " .. data.args

    local obj = vim.system(argv, { text = true }):wait()
    local lines = vim.split(obj.stdout, '\n')
    lines[#lines] = nil -- trim last empty line

    vim.fn.setqflist({}, "r", {
        lines = lines
    })

    vim.cmd.copen()
    vim.keymap.set('n', 'r', function() cmd(data) end, { buffer = 0 })
end

vim.api.nvim_create_user_command(
    "Tasker",
    cmd,
    {
        nargs = '*',
        complete = 'dir',
    }
)
