package models 

import "github.com/guregu/null/v5"

type RevenueStruct struct {
    FRC	    string      `json:"frc"`
    DATE_DT string      `json:"date_dt"`
    AMOUNT  float64     `json:"amount"`
}

type FactStruct struct {
    MONTH	    int		`json:"month"`
    MONTH_AMOUNT    null.Float	`json:"month_amount"`
}

type FrcList struct {
    FRC	    string	`json:"frc"`
}

type FrcUser struct {
    FRC	    string	`json:"frc"`
    USER    string	`json:"user"`
    LOGIN   string	`json:"login"`
}

type EstimateStruct struct {
    ID		    int		`json:"id"`
    FRC		    string	`json:"frc"`
    DATE_DT	    string	`json:"date_dt"`
    ESTIMATE_DATE   string	`json:"estimate_date"`
    EST_AMOUNT	    null.Float	`json:"est_amount"`
    HCL_AMOUNT	    null.Float	`json:"hcl_amount"`
    CONTR_AMOUNT    null.Float	`json:"contr_amount"`
}

type EstimateUpdateStruct struct {
    ID		    int		`json:"id"`
    FIELD	    string	`json:"field"`
    FIELD_VALUE	    int		`json:"field_value"`
}
