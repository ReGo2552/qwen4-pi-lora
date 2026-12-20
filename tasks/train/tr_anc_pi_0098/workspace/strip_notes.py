import os
import subprocess


def strip_notes(prepared):
    mark,notes = prepared
    env = {'PATH':os.environ['PATH'],'GIT_CONFIG_GLOBAL':os.devnull,
           'GIT_CONFIG_NOSYSTEM':'1','LC_ALL':'C'}
    reports = []
    for text in notes:
        command = ['git','-c','core.commentChar=#','stripspace','-s']
        result = subprocess.run(command, input=text, capture_output=True,
                                text=True,env=env,cwd='/')
        if result.returncode:
            raise ValueError(result.stderr)
        reports.append(result.stdout.splitlines())
    return reports
