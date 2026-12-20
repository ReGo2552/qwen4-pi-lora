import os
import subprocess


def collect_flags(data):
    text,keys = data
    output = []
    clean = {**os.environ,'GIT_CONFIG_NOSYSTEM':'1','GIT_CONFIG_GLOBAL':os.devnull}
    for key in keys:
        command = ['git','config','--no-includes','--file','-','--type','bool',
                   '--get',key]
        proc = subprocess.run(command,input=text,text=True,capture_output=True,env=clean)
        if proc.returncode not in (0,1): raise ValueError(proc.stderr)
        output.append([line == 'true' for line in proc.stdout.splitlines()])
    return output
