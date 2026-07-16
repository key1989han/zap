package zap

import "runtime"

// GetCallerInfo returns the correct caller information
func GetCallerInfo(skip int) (string, int, string) {
    pc, file, line, ok := runtime.Caller(skip + 1)
    if !ok {
        return "", 0, ""
    }
    fn := runtime.FuncForPC(pc)
    if fn == nil {
        return file, line, ""
    }
    return file, line, fn.Name()
}
